package inventory

import (
	"bytes"
	"context"
	"crypto/md5" // PAR2 format checksum only, never a security identity.
	"encoding/binary"
	"encoding/hex"
	"errors"
	"hash/crc32"
	"io"
	"os"
	"path"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/blisspixel/nemalo/internal/safeio"
)

const (
	par2First16KBytes     = 16 << 10
	par2MaxVerifySliceLen = 64 << 20
)

type par2SliceChecksum struct {
	md5   [16]byte
	crc32 uint32
}

func (r *par2Run) enableVerification() {
	r.verify = true
	r.ifsc = map[string]map[string][]par2SliceChecksum{}
	r.report.Scope = "packet_metadata_and_file_verification"
	r.report.Limitations = []string{
		"Set IDs and filenames are untrusted declarations. Verification reads only regular files already enumerated in the same folder as the PAR2 set.",
		"MD5 and IEEE CRC32 are PAR2 format checksums only, never security or library identities. Parity recovery slices remain unread and no repair is performed.",
		"Verification grants no import, publication, or cleanup authority; recovery files stay preserved.",
	}
}

func parseIFSC(body []byte) (string, []par2SliceChecksum, error) {
	if len(body) < 16 || (len(body)-16)%20 != 0 {
		return "", nil, errInvalidIFSC
	}
	fileID := hex.EncodeToString(body[:16])
	count := (len(body) - 16) / 20
	out := make([]par2SliceChecksum, count)
	for i := range count {
		off := 16 + i*20
		copy(out[i].md5[:], body[off:off+16])
		out[i].crc32 = binary.LittleEndian.Uint32(body[off+16 : off+20])
	}
	return fileID, out, nil
}

var errInvalidIFSC = errText("invalid_ifsc_packet")

type errText string

func (e errText) Error() string { return string(e) }

func (r *par2Run) recordIFSC(set *PAR2Set, fileID string, list []par2SliceChecksum) {
	if r.ifsc == nil {
		r.ifsc = map[string]map[string][]par2SliceChecksum{}
	}
	byFile := r.ifsc[set.ID]
	if byFile == nil {
		byFile = map[string][]par2SliceChecksum{}
		r.ifsc[set.ID] = byFile
	}
	if prev, exists := byFile[fileID]; exists {
		if !equalSliceChecksums(prev, list) {
			addConflict(set, "conflicting_ifsc_packets")
		}
		return
	}
	byFile[fileID] = list
}

func equalSliceChecksums(a, b []par2SliceChecksum) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// safePAR2DeclaredFilename enforces single-directory plain-basename containment
// for untrusted PAR2 FileDesc names (decision 0127), rejecting C0/C1 controls,
// Unicode bidi/format controls, trailing dots/spaces, and Windows reserved device names.
func safePAR2DeclaredFilename(name string) bool {
	if name == "" || len(name) > par2NameBytes || !utf8.ValidString(name) {
		return false
	}
	if name == "." || name == ".." || strings.ContainsAny(name, "/\\:\x00") {
		return false
	}
	if strings.HasSuffix(name, " ") || strings.HasSuffix(name, ".") {
		return false
	}
	for _, r := range name {
		if r < 0x20 || r == 0x7f || unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return false
		}
	}
	if path.Base(name) != name || path.Clean(name) != name {
		return false
	}
	return !isWindowsReservedDeviceName(name)
}

func isWindowsReservedDeviceName(name string) bool {
	stem, _, _ := strings.Cut(name, ".")
	upper := strings.ToUpper(strings.TrimRight(stem, " "))
	switch upper {
	case "CON", "PRN", "AUX", "NUL", "CONIN$", "CONOUT$":
		return true
	}
	if len(upper) == 4 && (strings.HasPrefix(upper, "COM") || strings.HasPrefix(upper, "LPT")) && upper[3] >= '1' && upper[3] <= '9' {
		return true
	}
	return false
}

func (r *par2Run) verifyProtectedFiles(ctx context.Context, root *os.Root, entries []Entry, limits Limits, report *Report) bool {
	byPath := make(map[string]Entry, len(entries))
	for _, e := range entries {
		byPath[e.Path] = e
	}
	anyIncomplete := !r.report.Complete
	anyDamagedOrMissing := false
	totalDeclared := 0

	for i := range r.report.Sets {
		set := &r.report.Sets[i]
		if len(set.Descriptions) == 0 {
			if len(set.Mains) > 0 || len(set.Conflicts) > 0 || set.Mismatched > 0 {
				anyIncomplete = true
			}
			continue
		}
		set.Verifications = make([]PAR2FileVerification, 0, len(set.Descriptions))

		setDir, singleDir := uniquePAR2SetDir(set.Files)
		hasConflictingMain := len(set.Mains) != 1 || containsString(set.Conflicts, "conflicting_main_packets")
		hasConflictingDesc := containsString(set.Conflicts, "conflicting_file_descriptions") || containsString(set.Conflicts, "filename_declared_for_multiple_file_ids")
		hasUnusableMeta := containsString(set.Conflicts, "unusable_metadata_packet")
		hasConflictingIFSC := containsString(set.Conflicts, "conflicting_ifsc_packets")
		hasUnusableIFSC := containsString(set.Conflicts, "unusable_ifsc_packet")
		sliceBytes := uint64(0)
		describedIDs := make(map[string]bool, len(set.Descriptions))
		for _, desc := range set.Descriptions {
			describedIDs[desc.FileID] = true
		}
		if len(set.Mains) == 1 {
			sliceBytes = set.Mains[0].SliceBytes
			for _, id := range set.Mains[0].FileIDs {
				if !describedIDs[id] {
					totalDeclared++
					set.Verifications = append(set.Verifications, PAR2FileVerification{
						FileID: id,
						Status: "not_verified",
						Detail: "missing_file_description",
					})
					anyIncomplete = true
				}
			}
		}

		for _, desc := range set.Descriptions {
			totalDeclared++
			if !singleDir {
				set.Verifications = append(set.Verifications, PAR2FileVerification{
					FileID:        desc.FileID,
					Status:        "not_verified",
					DeclaredBytes: desc.Bytes,
					Detail:        "set_spans_multiple_directories",
				})
				anyIncomplete = true
				continue
			}
			if hasConflictingMain || hasConflictingDesc || hasUnusableMeta || hasConflictingIFSC || hasUnusableIFSC {
				detail := "conflicting_or_missing_set_metadata"
				switch {
				case hasUnusableMeta && !hasConflictingMain && !hasConflictingDesc:
					detail = "unusable_metadata_packet"
				case hasConflictingIFSC && !hasConflictingMain && !hasConflictingDesc:
					detail = "conflicting_ifsc_packets"
				case hasUnusableIFSC && !hasConflictingMain && !hasConflictingDesc:
					detail = "unusable_ifsc_packet"
				}
				set.Verifications = append(set.Verifications, PAR2FileVerification{
					FileID:        desc.FileID,
					Status:        "not_verified",
					DeclaredBytes: desc.Bytes,
					Detail:        detail,
				})
				anyIncomplete = true
				continue
			}
			if desc.NameHex != "" || !safePAR2DeclaredFilename(desc.Name) {
				set.Verifications = append(set.Verifications, PAR2FileVerification{
					FileID:        desc.FileID,
					Status:        "unsafe_declared_name",
					DeclaredBytes: desc.Bytes,
					Detail:        "declared filename rejected by single-directory containment boundary",
				})
				anyIncomplete = true
				continue
			}
			rel := desc.Name
			if setDir != "." {
				rel = setDir + "/" + desc.Name
			}
			entry, exists := byPath[rel]
			if !exists {
				set.Verifications = append(set.Verifications, PAR2FileVerification{
					FileID:        desc.FileID,
					Path:          rel,
					Status:        "missing",
					DeclaredBytes: desc.Bytes,
				})
				anyDamagedOrMissing = true
				continue
			}
			if entry.Kind == "link" || entry.Kind == "special" || entry.Kind == "directory" || entry.Kind == "unreadable" {
				set.Verifications = append(set.Verifications, PAR2FileVerification{
					FileID:        desc.FileID,
					Path:          rel,
					Status:        "unsafe_entry_type",
					DeclaredBytes: desc.Bytes,
					Detail:        "non-regular entry not opened",
				})
				anyIncomplete = true
				continue
			}
			var sliceSpecs []par2SliceChecksum
			if !hasConflictingIFSC && r.ifsc != nil {
				sliceSpecs = r.ifsc[set.ID][desc.FileID]
			}
			v, inc := verifyOneProtectedFile(ctx, root, rel, desc, sliceBytes, sliceSpecs, limits, report)
			set.Verifications = append(set.Verifications, v)
			if inc {
				anyIncomplete = true
			}
			if v.Status == "damaged" || v.Status == "missing" {
				anyDamagedOrMissing = true
			}
		}
	}

	switch {
	case anyIncomplete:
		r.report.ProtectedData = "incomplete"
		r.report.Complete = false
	case totalDeclared == 0:
		r.report.ProtectedData = "no_declared_files"
	case anyDamagedOrMissing:
		r.report.ProtectedData = "damaged_or_missing"
	default:
		r.report.ProtectedData = "verified"
	}
	return anyIncomplete
}

func uniquePAR2SetDir(files []string) (string, bool) {
	if len(files) == 0 {
		return "", false
	}
	dir := path.Dir(files[0])
	for _, f := range files[1:] {
		if path.Dir(f) != dir {
			return "", false
		}
	}
	return dir, true
}

func verifyOneProtectedFile(ctx context.Context, root *os.Root, rel string, desc PAR2Description, sliceBytes uint64, sliceSpecs []par2SliceChecksum, limits Limits, report *Report) (PAR2FileVerification, bool) {
	v := PAR2FileVerification{
		FileID:        desc.FileID,
		Path:          rel,
		DeclaredBytes: desc.Bytes,
	}
	if err := ctx.Err(); err != nil {
		v.Status, v.Detail = "unreadable", err.Error()
		return v, true
	}
	before, err := root.Lstat(rel)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			v.Status = "missing"
			return v, false
		}
		v.Status, v.Detail = "unreadable", err.Error()
		return v, true
	}
	if !before.Mode().IsRegular() {
		v.Status, v.Detail = "unsafe_entry_type", "non-regular entry not opened"
		return v, true
	}
	v.ObservedBytes = before.Size()
	if before.Size() > limits.FileBytes || before.Size() > limits.TotalBytes-report.BytesRead {
		v.Status, v.Detail = "budget_exceeded", errReadLimit.Error()
		return v, true
	}
	f, err := safeio.OpenRegular(root, rel, before, os.O_RDONLY)
	if err != nil {
		v.Status, v.Detail = "unreadable", err.Error()
		return v, true
	}
	defer f.Close()

	opened, err := f.Stat()
	if err != nil || !opened.Mode().IsRegular() || !os.SameFile(before, opened) || opened.Size() != before.Size() || !opened.ModTime().Equal(before.ModTime()) {
		v.Status, v.Detail = "source_changed", "file changed before verification"
		return v, true
	}

	fullMD5 := md5.New()
	first16K := md5.New()
	firstRem := min(before.Size(), int64(par2First16KBytes))

	const par2MaxVerifySlices = par2IFSCMaxBytes / 20
	checkSlices := len(sliceSpecs) > 0 && sliceBytes > 0 && sliceBytes <= par2MaxVerifySliceLen && sliceBytes <= uint64(limits.FileBytes)
	if checkSlices && before.Size() > 0 {
		neededSlices := uint64(before.Size()) / sliceBytes
		if uint64(before.Size())%sliceBytes != 0 {
			neededSlices++
		}
		if neededSlices > par2MaxVerifySlices {
			checkSlices = false
		}
	}
	slicesSkipped := len(sliceSpecs) > 0 && !checkSlices
	if slicesSkipped {
		switch {
		case sliceBytes == 0:
			v.Detail = "missing_or_zero_slice_size"
		case sliceBytes > par2MaxVerifySliceLen || sliceBytes > uint64(limits.FileBytes):
			v.Detail = "slice_size_exceeds_verification_limit"
		default:
			v.Detail = "slice_count_exceeds_verification_limit"
		}
	}

	var (
		curSliceMD5  = md5.New()
		curSliceCRC  = crc32.NewIEEE()
		curSliceFill uint64
		sliceIndex   int
		readBytes    int64
	)
	finishSlice := func() error {
		if !checkSlices {
			return nil
		}
		if curSliceFill < sliceBytes {
			pad := sliceBytes - curSliceFill
			remFile := max(int64(0), limits.FileBytes-readBytes)
			remTotal := max(int64(0), limits.TotalBytes-report.BytesRead)
			if pad > uint64(remFile) || pad > uint64(remTotal) {
				slicesSkipped = true
				checkSlices = false
				v.Detail = "slice_padding_exceeds_verification_limit"
				return nil
			}
			if err := padZeros(ctx, curSliceMD5, curSliceCRC, pad); err != nil {
				return err
			}
			report.BytesRead += int64(pad)
		}
		v.SlicesTotal++
		if sliceIndex < len(sliceSpecs) && bytes.Equal(curSliceMD5.Sum(nil), sliceSpecs[sliceIndex].md5[:]) && curSliceCRC.Sum32() == sliceSpecs[sliceIndex].crc32 {
			v.SlicesMatched++
		} else {
			v.SlicesDamaged++
		}
		curSliceMD5.Reset()
		curSliceCRC.Reset()
		curSliceFill = 0
		sliceIndex++
		return nil
	}

	buf := make([]byte, 32<<10)
	for readBytes < before.Size() {
		if err := ctx.Err(); err != nil {
			v.Status, v.Detail = "unreadable", err.Error()
			return v, true
		}
		want := int(min(int64(len(buf)), before.Size()-readBytes))
		if int64(want) > limits.FileBytes-readBytes || int64(want) > limits.TotalBytes-report.BytesRead {
			v.Status, v.Detail = "budget_exceeded", errReadLimit.Error()
			return v, true
		}
		n, readErr := f.ReadAt(buf[:want], readBytes)
		if n > 0 {
			chunk := buf[:n]
			readBytes += int64(n)
			report.BytesRead += int64(n)
			_, _ = fullMD5.Write(chunk)
			if firstRem > 0 {
				take := int(min(int64(n), firstRem))
				_, _ = first16K.Write(chunk[:take])
				firstRem -= int64(take)
			}
			if checkSlices {
				for len(chunk) > 0 {
					space := sliceBytes - curSliceFill
					take := int(min(uint64(len(chunk)), space))
					_, _ = curSliceMD5.Write(chunk[:take])
					_, _ = curSliceCRC.Write(chunk[:take])
					curSliceFill += uint64(take)
					chunk = chunk[take:]
					if curSliceFill == sliceBytes {
						if err := finishSlice(); err != nil {
							v.Status, v.Detail = "unreadable", err.Error()
							return v, true
						}
					}
				}
			}
		}
		if readErr != nil && readErr != io.EOF {
			v.Status, v.Detail = "unreadable", readErr.Error()
			return v, true
		}
		if n == 0 {
			v.Status, v.Detail = "source_changed", "unexpected EOF during verification"
			return v, true
		}
	}
	if checkSlices && curSliceFill > 0 {
		if err := finishSlice(); err != nil {
			v.Status, v.Detail = "unreadable", err.Error()
			return v, true
		}
	}
	if checkSlices && sliceIndex < len(sliceSpecs) {
		missingSlices := len(sliceSpecs) - sliceIndex
		v.SlicesTotal += missingSlices
		v.SlicesDamaged += missingSlices
	}

	after, statErr := f.Stat()
	if statErr != nil || !after.Mode().IsRegular() || !os.SameFile(before, after) || after.Size() != before.Size() || !after.ModTime().Equal(before.ModTime()) {
		v.Status, v.Detail = "source_changed", "file changed while verifying"
		v.MD5First16KMatch, v.MD5Match = false, false
		v.SlicesTotal, v.SlicesMatched, v.SlicesDamaged = 0, 0, 0
		return v, true
	}

	v.MD5First16KMatch = hex.EncodeToString(first16K.Sum(nil)) == desc.MD5First
	v.MD5Match = hex.EncodeToString(fullMD5.Sum(nil)) == desc.MD5
	sizeMatch := uint64(before.Size()) == desc.Bytes

	if sizeMatch && v.MD5First16KMatch && v.MD5Match && v.SlicesDamaged == 0 {
		if slicesSkipped {
			v.Status = "not_verified"
			return v, true
		}
		v.Status = "verified"
		return v, false
	}
	v.Status = "damaged"
	switch {
	case !sizeMatch:
		v.Detail = "size_mismatch"
	case v.SlicesDamaged > 0:
		v.Detail = "damaged_slices"
	default:
		v.Detail = "checksum_mismatch"
	}
	return v, slicesSkipped
}

var par2ZeroBlock [32 << 10]byte

func padZeros(ctx context.Context, h1, h2 io.Writer, count uint64) error {
	for count > 0 {
		if err := ctx.Err(); err != nil {
			return err
		}
		step := int(min(count, uint64(len(par2ZeroBlock))))
		_, _ = h1.Write(par2ZeroBlock[:step])
		_, _ = h2.Write(par2ZeroBlock[:step])
		count -= uint64(step)
	}
	return nil
}
