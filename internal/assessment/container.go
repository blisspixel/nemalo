package assessment

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/xml"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"io/fs"
	"mime"
	"net/url"
	"path"
	"sort"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/blisspixel/nemalo/internal/audio"
	"github.com/blisspixel/nemalo/internal/pdftext"
	"golang.org/x/net/html"
)

var ErrLimit = errors.New("container inspection limit exceeded")

// MaxContentEPUBUnits is the reading-order document ceiling enforced by
// content retrieval. Kept in sync with content.MaxEPUBUnits.
const MaxContentEPUBUnits = 2048

type Checks struct {
	Signature          string     `json:"signature"`
	ZIPCRC             string     `json:"zip_crc"`
	EPUBPackage        string     `json:"epub_package"`
	Conformance        string     `json:"conformance"`
	ContentReview      string     `json:"content_review"`
	Members            int        `json:"members,omitempty"`
	Warnings           []string   `json:"warnings,omitempty"`
	AccessRestrictions []string   `json:"access_restrictions,omitempty"`
	EPUB               *EPUBFacts `json:"epub,omitempty"`
	// PDF holds the page tree facts of a PDF whose tree could be walked.
	PDF *pdftext.Facts `json:"pdf,omitempty"`
	// MP3 holds the frame index facts of an MP3 whose frames were indexed.
	MP3 *MP3Facts `json:"mp3,omitempty"`
	// MP4 holds the sample table facts of an M4B or M4A whose samples were
	// located.
	MP4 *MP4Facts `json:"mp4,omitempty"`
}

// MP4Facts summarize the sample tables of one MP4 audio file. Every sample of
// every track was located inside the file's media data; none was decoded.
// Notes are measured facts that do not change what plays.
type MP4Facts struct {
	Brand             string   `json:"brand"`
	Codec             string   `json:"codec"`
	SampleRate        int      `json:"sample_rate"`
	Channels          int      `json:"channels"`
	Samples           int      `json:"samples"`
	EncodedDurationMs int64    `json:"encoded_duration_ms"`
	Chapters          int      `json:"chapters"`
	ChapterSource     string   `json:"chapter_source,omitempty"`
	Notes             []string `json:"notes"`
}

// MP3Facts summarize the MPEG frame index of one track. Notes are measured
// differences that do not affect what plays, such as a declared length that
// disagrees with the frames or a nonstandard trailing tag. Nothing is decoded.
type MP3Facts struct {
	Format            string   `json:"format"`
	SampleRate        int      `json:"sample_rate"`
	Channels          int      `json:"channels"`
	Frames            int      `json:"frames"`
	EncodedDurationMs int64    `json:"encoded_duration_ms"`
	Notes             []string `json:"notes"`
}

type EPUBFacts struct {
	Titles                []string         `json:"titles"`
	Languages             []string         `json:"languages"`
	Identifiers           []EPUBIdentifier `json:"identifiers"`
	IdentifiersOmitted    int              `json:"identifiers_omitted,omitempty"`
	ReadingOrderDocuments int              `json:"reading_order_documents"`
	Images                int              `json:"images"`
	TextCharacters        int              `json:"non_whitespace_body_text_characters"`
	ExpandedBytes         uint64           `json:"expanded_bytes"`
	PageCountStatus       string           `json:"page_count_status"`
	// ObfuscatedFonts are font members scrambled with the IDPF or Adobe font
	// obfuscation algorithm. That is not DRM; the text is unaffected.
	ObfuscatedFonts []string `json:"obfuscated_fonts,omitempty"`
	// ContentReadability is non-empty when an EPUB exceeds a content-retrieval
	// budget even though its container checks passed.
	ContentReadability string `json:"content_readability,omitempty"`
}

// EPUBIdentifier is one package identifier string. It is not a work, edition,
// recording, or track assignment.
type EPUBIdentifier struct {
	Value         string `json:"value"`
	Scheme        string `json:"scheme,omitempty"`
	PackageUnique bool   `json:"package_unique,omitempty"`
}

// Inspect performs bounded container checks without rendering or executing content.
// PDF/MP3 signatures are candidates, not parser, decoder, or malware validation.
func Inspect(r io.ReaderAt, size int64, format string) (Checks, error) {
	return InspectContext(context.Background(), r, size, format)
}

func InspectContext(ctx context.Context, r io.ReaderAt, size int64, format string) (Checks, error) {
	return inspectContext(ctx, r, size, format, nil, nil, nil, nil)
}

// EPUBDocument identifies an actual spine entry, not an inferred chapter. Data
// is a bounded member body valid only during the visitor call.
type EPUBDocument struct {
	Package string
	Path    string
	Media   string
	Linear  string
	Index   int
	Data    []byte
	Members map[string]EPUBMember
}

type EPUBMember struct {
	SHA256 string
	Bytes  uint64
	Media  string
}

// VisitEPUB shares container/package validation with assessment. The visitor
// must not publish results before the whole operation succeeds. No resources
// are fetched, rendered, executed, or extracted to disk.
func VisitEPUB(ctx context.Context, r io.ReaderAt, size int64, visit func(EPUBDocument) error) (Checks, error) {
	return inspectContext(ctx, r, size, "epub", visit, nil, nil, nil)
}

// VisitEPUBTolerant runs the same ZIP, manifest, active-content, and budget
// checks as VisitEPUB while skipping spine itemrefs that name no manifest item
// and returning how many were skipped (decision 0143).
func VisitEPUBTolerant(ctx context.Context, r io.ReaderAt, size int64, visit func(EPUBDocument) error) (Checks, int, error) {
	var skipped int
	c, err := inspectContext(ctx, r, size, "epub", visit, nil, nil, &skipped)
	return c, skipped, err
}

// EPUBNavSource is one navigation document declared by the package. Bytes are
// the member body when it fits the read budget. Problem is set instead of
// failing package validation: a missing or oversized table of contents is a
// content fact, not a broken ZIP.
type EPUBNavSource struct {
	Package string
	Kind    string
	Path    string
	Media   string
	Data    []byte
	Problem string
}

// EPUBNavigation collects manifest navigation documents while the package is
// validated. Inspect does not retain it.
type EPUBNavigation struct {
	Sources []EPUBNavSource
	// Pagination is each package's declared source of its page markers.
	Pagination []EPUBPagination
}

// EPUBPagination is what a package states about the source of its page
// markers: dc:source values refined as source-of pagination, and any
// pageBreakSource property. Neither is checked against a print edition.
type EPUBPagination struct {
	Package          string
	Sources          []string
	PageBreakSources []string
}

// ReadEPUBNavigation validates the EPUB and returns declared NAV and NCX
// members. It does not fetch remote hrefs or run document scripts.
func ReadEPUBNavigation(ctx context.Context, r io.ReaderAt, size int64) (EPUBNavigation, Checks, error) {
	var nav EPUBNavigation
	c, err := inspectContext(ctx, r, size, "epub", nil, nil, &nav, nil)
	return nav, c, err
}

// ReadEPUBNavigationTolerant validates the EPUB and returns declared NAV and
// NCX members while skipping spine itemrefs that name no manifest item
// (decision 0143).
func ReadEPUBNavigationTolerant(ctx context.Context, r io.ReaderAt, size int64) (EPUBNavigation, Checks, int, error) {
	var nav EPUBNavigation
	var skipped int
	c, err := inspectContext(ctx, r, size, "epub", nil, nil, &nav, &skipped)
	return nav, c, skipped, err
}

type memberRequest struct {
	name  string
	limit uint64
	data  []byte
	// cover selects the declared cover image instead of a named member;
	// name, media and declaration are then filled from the package.
	cover              bool
	media, declaration string
	packagePath        string
}

// VisitEPUBResource performs the same complete bounded validation and returns
// only the selected validated local member. It never resolves URLs or paths.
func VisitEPUBResource(ctx context.Context, r io.ReaderAt, size int64, visit func(EPUBDocument) error, name string, limit uint64) (Checks, []byte, error) {
	if limit > 8<<20 {
		return Checks{}, nil, ErrLimit
	}
	request := &memberRequest{name: name, limit: limit}
	c, err := inspectContext(ctx, r, size, "epub", visit, request, nil, nil)
	if err != nil {
		return c, nil, err
	}
	return c, request.data, err
}

// VisitEPUBResourceTolerant performs the same bounded container, manifest, and
// resource validation as VisitEPUBResource while skipping spine itemrefs that
// name no manifest item (decision 0143).
func VisitEPUBResourceTolerant(ctx context.Context, r io.ReaderAt, size int64, visit func(EPUBDocument) error, name string, limit uint64) (Checks, []byte, int, error) {
	if limit > 8<<20 {
		return Checks{}, nil, 0, ErrLimit
	}
	request := &memberRequest{name: name, limit: limit}
	var skipped int
	c, err := inspectContext(ctx, r, size, "epub", visit, request, nil, &skipped)
	if err != nil {
		return c, nil, skipped, err
	}
	return c, request.data, skipped, err
}

func inspectContext(ctx context.Context, r io.ReaderAt, size int64, format string, visit func(EPUBDocument) error, resource *memberRequest, nav *EPUBNavigation, skippedSpine *int) (Checks, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	r = contextAt{ctx, r}
	c := Checks{Signature: "not_checked", ZIPCRC: "not_applicable", EPUBPackage: "not_applicable", Conformance: "not_checked", ContentReview: "not_checked"}
	if size <= 0 || size > MaxFileBytes(format) {
		return c, errors.Join(ErrLimit, errors.New("invalid asset size"))
	}
	header := make([]byte, min(size, int64(8)))
	if n, err := r.ReadAt(header, 0); n != len(header) || (err != nil && !errors.Is(err, io.EOF)) {
		if err == nil {
			err = io.ErrUnexpectedEOF
		}
		return c, err
	}
	switch format {
	case "acsm":
		head := make([]byte, min(size, int64(16<<10)))
		if n, err := r.ReadAt(head, 0); n != len(head) || (err != nil && !errors.Is(err, io.EOF)) {
			if err == nil {
				err = io.ErrUnexpectedEOF
			}
			return c, err
		}
		if !detectACSM(head) {
			return c, errors.New("ACSM fulfillment token missing")
		}
		c.Signature = "adobe_acsm_fulfillment_stub"
		c.ContentReview = "protected_loan_stub_acsm"
		c.Warnings = append(c.Warnings, "protected_loan_stub_acsm: Adobe ACSM loan fulfillment stub; not an open book file; open in its authorized provider reader")
		return c, nil
	case "pdf":
		if !bytes.HasPrefix(header, []byte("%PDF-")) {
			return c, errors.New("PDF header missing")
		}
		tail := make([]byte, min(size, int64(2048)))
		if n, err := r.ReadAt(tail, size-int64(len(tail))); n != len(tail) || (err != nil && !errors.Is(err, io.EOF)) {
			if err == nil {
				err = io.ErrUnexpectedEOF
			}
			return c, err
		}
		if !bytes.Contains(tail, []byte("%%EOF")) {
			return c, errors.New("PDF end marker missing")
		}
		c.Signature = "pdf_header_and_end_marker"
		// Walk the page tree and labels without reading page content. A tree
		// that cannot be walked is a warning that keeps the file in review.
		data := make([]byte, size)
		if n, err := r.ReadAt(data, 0); int64(n) != size || (err != nil && !errors.Is(err, io.EOF)) {
			if err == nil {
				err = io.ErrUnexpectedEOF
			}
			return c, err
		}
		facts, err := pdftext.Inspect(ctx, data, pdftext.Defaults())
		switch {
		case ctx.Err() != nil:
			return c, ctx.Err()
		case errors.Is(err, pdftext.ErrEncrypted):
			c.Warnings = append(c.Warnings, "pdf_encrypted_page_tree_not_read")
			if !containsString(c.AccessRestrictions, "pdf_encrypted") {
				c.AccessRestrictions = append(c.AccessRestrictions, "pdf_encrypted")
			}
		case errors.Is(err, pdftext.ErrBudget):
			c.Warnings = append(c.Warnings, "pdf_page_tree_over_budget")
		case err != nil:
			c.Warnings = append(c.Warnings, "pdf_page_tree_unreadable")
		default:
			c.PDF = &facts
			if facts.Partial {
				c.Warnings = append(c.Warnings, "pdf_page_tree_partial")
			}
			// Active content keeps the file in review; nothing is removed.
			c.Warnings = append(c.Warnings, facts.ActiveContent...)
			if len(facts.ActiveContent) > 0 && !containsString(c.AccessRestrictions, "active_content") {
				c.AccessRestrictions = append(c.AccessRestrictions, "active_content")
			}
		}
	case "mp3":
		if !bytes.HasPrefix(header, []byte("ID3")) && !(len(header) >= 2 && header[0] == 0xff && header[1]&0xe0 == 0xe0) {
			return c, errors.New("MP3 candidate signature missing")
		}
		c.Signature = "mp3_candidate_only"
		data := make([]byte, size)
		if n, err := r.ReadAt(data, 0); int64(n) != size || (err != nil && !errors.Is(err, io.EOF)) {
			if err == nil {
				err = io.ErrUnexpectedEOF
			}
			return c, err
		}
		track, err := audio.Probe(ctx, data)
		switch {
		case ctx.Err() != nil:
			return c, ctx.Err()
		case err != nil || track.Frames == 0:
			c.Warnings = append(c.Warnings, "mp3_frames_not_indexed")
		default:
			c.Signature = "mp3_frames_indexed"
			facts := &MP3Facts{Format: track.Format, SampleRate: track.SampleRate, Channels: track.Channels, Frames: track.Frames, EncodedDurationMs: track.EncodedDurationMs, Notes: []string{}}
			// A frame count the file itself declares, but does not hold, means
			// it was cut short; bytes between frames mean damage. Both keep the
			// file in review.
			if f := track.Declared.Frames; f != nil && *f != int64(track.Frames) {
				c.Warnings = append(c.Warnings, "mp3_declared_frames_differ")
			}
			for _, g := range track.Gaps {
				if g.Kind == "trailing_truncated_frame" {
					c.Warnings = append(c.Warnings, "mp3_truncated_frame")
					break
				}
			}
			for _, g := range track.Gaps {
				if strings.HasPrefix(g.Kind, "trailing_") && g.Kind != "trailing_truncated_frame" {
					facts.Notes = append(facts.Notes, "mp3_unindexed_trailing_region")
					break
				}
			}
			for _, g := range track.Gaps {
				if strings.HasPrefix(g.Kind, "unindexed_tail_") {
					c.Warnings = append(c.Warnings, "mp3_large_unindexed_trailing_region")
					break
				}
			}
			for _, g := range track.Gaps {
				if !strings.HasPrefix(g.Kind, "trailing_") && !strings.HasPrefix(g.Kind, "unindexed_tail_") && g.End > track.AudioStart {
					c.Warnings = append(c.Warnings, "mp3_unindexed_regions_between_frames")
					break
				}
			}
			if l := track.Declared.LengthMs; l != nil && (*l-track.EncodedDurationMs > 1000 || track.EncodedDurationMs-*l > 1000) {
				facts.Notes = append(facts.Notes, "mp3_declared_length_differs")
			}
			c.MP3 = facts
		}
	case "m4b", "m4a":
		if len(header) < 8 || string(header[4:8]) != "ftyp" {
			return c, errors.New("MP4 file type box missing")
		}
		c.Signature = "mp4_candidate_only"
		// The sample tables are read through r; media data is never loaded.
		m, err := audio.ProbeMP4(ctx, r, size)
		switch {
		case ctx.Err() != nil:
			return c, ctx.Err()
		case err != nil:
			c.Warnings = append(c.Warnings, "mp4_samples_not_indexed")
			// A box past the end is measured even when nothing indexed.
			c.Warnings = append(c.Warnings, m.Findings...)
		default:
			c.Signature = "mp4_samples_indexed"
			c.Warnings = append(c.Warnings, m.Findings...)
			if m.Encrypted() {
				c.AccessRestrictions = append(c.AccessRestrictions, audio.MP4Encrypted)
			}
			c.MP4 = &MP4Facts{Brand: m.Brand, Codec: m.Codec, SampleRate: m.SampleRate, Channels: m.Channels, Samples: m.Samples, EncodedDurationMs: m.EncodedDurationMs, Chapters: len(m.Chapters), ChapterSource: m.ChapterSource, Notes: m.Notes}
		}
	case "epub":
		if !bytes.HasPrefix(header, []byte("PK\x03\x04")) {
			return c, errors.New("ZIP signature missing")
		}
		c.Signature = "zip"
		if err := inspectEPUB(ctx, r, size, &c, visit, resource, nav, skippedSpine); err != nil {
			return c, err
		}
	default:
		return c, errors.New("unsupported assessment format")
	}
	return c, nil
}

func inspectEPUB(ctx context.Context, r io.ReaderAt, size int64, c *Checks, visit func(EPUBDocument) error, resource *memberRequest, nav *EPUBNavigation, skippedSpine *int) error {
	// Bound directory parsing before zip.NewReader can allocate per-member state.
	z, err := OpenZIP(ctx, r, size, 2<<20, 1<<30, 10000)
	if err != nil {
		return err
	}
	if len(z.File) == 0 || len(z.File) > 10000 {
		return errors.Join(ErrLimit, errors.New("EPUB member count outside limits"))
	}
	if err := compressedLayout(z.File, size); err != nil {
		return err
	}
	files := map[string]*zip.File{}
	members := map[string]EPUBMember{}
	type htmlMeasurement struct {
		characters int
		active     bool
		external   bool
	}
	measured := map[[2]string]htmlMeasurement{}
	var expanded uint64
	for _, f := range z.File {
		if err := ctx.Err(); err != nil {
			return err
		}
		name := strings.TrimSuffix(f.Name, "/")
		if !fs.ValidPath(name) || strings.ContainsAny(name, "\\:\x00") || f.Mode()&fs.ModeSymlink != 0 || (!f.FileInfo().IsDir() && !f.Mode().IsRegular()) || files[f.Name] != nil {
			return fmt.Errorf("unsafe or duplicate EPUB member %q", f.Name)
		}
		if f.Flags&0x1 != 0 {
			return fmt.Errorf("encrypted EPUB ZIP member %q", f.Name)
		}
		files[f.Name] = f
		if f.UncompressedSize64 > 32<<20 || expanded > 128<<20-f.UncompressedSize64 {
			return errors.Join(ErrLimit, errors.New("EPUB expanded size exceeds limit"))
		}
		expanded += f.UncompressedSize64
		body, err := f.Open()
		if err != nil {
			return err
		}
		crc := crc32.NewIEEE()
		h := sha256.New()
		var destination io.Writer = crc
		if visit != nil {
			destination = io.MultiWriter(h, crc)
		}
		n, err := io.Copy(destination, io.LimitReader(contextReader{ctx, body}, int64(f.UncompressedSize64)+1))
		closeErr := body.Close()
		if err != nil || closeErr != nil || n != int64(f.UncompressedSize64) || crc.Sum32() != f.CRC32 {
			return fmt.Errorf("EPUB member failed CRC/length checks: %q", f.Name)
		}
		if visit != nil {
			members[f.Name] = EPUBMember{SHA256: hex.EncodeToString(h.Sum(nil)), Bytes: f.UncompressedSize64}
		}
	}
	c.Members, c.ZIPCRC = len(files), "passed"
	c.EPUB = &EPUBFacts{ExpandedBytes: expanded, PageCountStatus: "unknown_no_fixed_page_count", Titles: []string{}, Languages: []string{}, Identifiers: []EPUBIdentifier{}}
	epubEncryption(files, c)
	mt, err := member(files, "mimetype", 128)
	if err != nil || string(mt) != "application/epub+zip" || z.File[0].Name != "mimetype" || z.File[0].Method != zip.Store {
		return errors.New("invalid EPUB mimetype placement, compression, or value")
	}
	container, err := member(files, "META-INF/container.xml", 1<<20)
	if err != nil {
		return err
	}
	var doc struct {
		XMLName xml.Name `xml:"urn:oasis:names:tc:opendocument:xmlns:container container"`
		Roots   []struct {
			Path  string `xml:"full-path,attr"`
			Media string `xml:"media-type,attr"`
		} `xml:"rootfiles>rootfile"`
	}
	if err := xml.Unmarshal(container, &doc); err != nil || len(doc.Roots) == 0 || len(doc.Roots) > 8 {
		return errors.New("invalid EPUB container document")
	}
	var manifestBytes, spineBytes uint64
	const maxInspectMemberBytes uint64 = 128 << 20
	readBounded := func(name string, limit uint64, used *uint64) ([]byte, error) {
		if *used >= maxInspectMemberBytes {
			return nil, errors.Join(ErrLimit, errors.New("EPUB cumulative read size exceeds limit"))
		}
		remain := maxInspectMemberBytes - *used
		if limit > remain {
			limit = remain
		}
		b, err := member(files, name, limit)
		if err != nil {
			return nil, err
		}
		*used += uint64(len(b))
		return b, nil
	}
	for _, entry := range doc.Roots {
		if !fs.ValidPath(entry.Path) || strings.ContainsAny(entry.Path, "\\:") || entry.Media != "application/oebps-package+xml" {
			return errors.New("invalid EPUB package path or media type")
		}
		data, err := member(files, entry.Path, 2<<20)
		if err != nil {
			return err
		}
		var pkg struct {
			XMLName     xml.Name        `xml:"http://www.idpf.org/2007/opf package"`
			UniqueID    string          `xml:"unique-identifier,attr"`
			Titles      []string        `xml:"metadata>title"`
			Languages   []string        `xml:"metadata>language"`
			Identifiers []opfIdentifier `xml:"metadata>identifier"`
			Items       []struct {
				ID         string `xml:"id,attr"`
				Href       string `xml:"href,attr"`
				Media      string `xml:"media-type,attr"`
				Properties string `xml:"properties,attr"`
			} `xml:"manifest>item"`
			Metas []opfMeta `xml:"metadata>meta"`
			Spine []struct {
				ID     string `xml:"idref,attr"`
				Linear string `xml:"linear,attr"`
			} `xml:"spine>itemref"`
		}
		if err := xml.Unmarshal(data, &pkg); err != nil || len(pkg.Items) == 0 || len(pkg.Spine) == 0 || len(pkg.Items) > 10000 || len(pkg.Spine) > 10000 {
			return errors.New("invalid EPUB package manifest or spine")
		}
		ids := map[string]bool{}
		local := map[string]bool{}
		coverID := ""
		text := map[string]int{}
		documents := map[string]EPUBDocument{}
		c.EPUB.Titles = append(c.EPUB.Titles, pkg.Titles...)
		c.EPUB.Languages = append(c.EPUB.Languages, pkg.Languages...)
		kept, omitted := collectIdentifiers(c.EPUB.Identifiers, pkg.UniqueID, pkg.Identifiers)
		c.EPUB.Identifiers = kept
		c.EPUB.IdentifiersOmitted += omitted
		if len(pkg.Titles) == 0 || len(pkg.Languages) == 0 {
			c.Warnings = append(c.Warnings, "title or language metadata missing")
		}
		for _, item := range pkg.Items {
			if item.ID == "" || ids[item.ID] || item.Href == "" {
				return errors.New("invalid EPUB manifest identity")
			}
			ids[item.ID] = true
			documents[item.ID] = EPUBDocument{Package: entry.Path, Path: item.Href, Media: item.Media}
			for _, property := range strings.Fields(item.Properties) {
				if property == "cover-image" && coverID == "" {
					coverID = item.ID
				}
				if property == "scripted" {
					c.Warnings = append(c.Warnings, "scripted manifest item declared")
					c.AccessRestrictions = append(c.AccessRestrictions, "scripted_manifest_item")
				}
			}
			// Remote resource declarations need content policy review; never fetch them.
			if strings.Contains(item.Href, ":") || strings.HasPrefix(item.Href, "//") {
				c.Warnings = append(c.Warnings, "remote manifest resource declared")
				continue
			}
			reference, err := url.Parse(item.Href)
			if err != nil || reference.RawQuery != "" || strings.HasPrefix(reference.Path, "/") || strings.ContainsAny(reference.Path, "\\:\x00") {
				return errors.New("invalid EPUB member reference")
			}
			name := path.Join(path.Dir(entry.Path), reference.Path)
			if !fs.ValidPath(name) || files[name] == nil {
				return fmt.Errorf("EPUB manifest references missing member %q", name)
			}
			documents[item.ID] = EPUBDocument{Package: entry.Path, Path: name, Media: item.Media}
			local[item.ID] = true
			if visit != nil {
				m := members[name]
				m.Media = item.Media
				members[name] = m
			}
			baseMedia := strings.ToLower(strings.TrimSpace(item.Media))
			if parsedMedia, _, err := mime.ParseMediaType(item.Media); err == nil {
				baseMedia = parsedMedia
			} else if semi, _, ok := strings.Cut(baseMedia, ";"); ok {
				baseMedia = strings.TrimSpace(semi)
			}
			if strings.HasPrefix(baseMedia, "image/") {
				c.EPUB.Images++
			}
			if baseMedia == "application/xhtml+xml" || baseMedia == "text/html" {
				// The same member can have declarations with different parsing
				// rules. An HTML measurement cannot stand in for XHTML inspection.
				key := [2]string{name, baseMedia}
				facts, ok := measured[key]
				if !ok {
					data, err := readBounded(name, 32<<20, &manifestBytes)
					if err != nil {
						return err
					}
					n, active, external, err := htmlDocumentPolicyContext(ctx, data, baseMedia == "application/xhtml+xml")
					if err != nil {
						return fmt.Errorf("EPUB document %q: %w", name, err)
					}
					facts = htmlMeasurement{n, active, external}
					measured[key] = facts
				}
				text[item.ID] = facts.characters
				if facts.active || facts.external {
					c.Warnings = append(c.Warnings, "active or externally referenced content in "+name)
				}
				if facts.active && !containsString(c.AccessRestrictions, "active_content") {
					c.AccessRestrictions = append(c.AccessRestrictions, "active_content")
				}
			} else if baseMedia == "image/svg+xml" {
				key := [2]string{name, baseMedia}
				facts, ok := measured[key]
				if !ok {
					data, err := readBounded(name, 32<<20, &manifestBytes)
					if err != nil {
						return err
					}
					active, external, err := xhtmlPolicyIndicators(ctx, data)
					if err != nil {
						return fmt.Errorf("EPUB document %q: %w", name, err)
					}
					facts = htmlMeasurement{0, active, external}
					measured[key] = facts
				}
				if facts.active || facts.external {
					c.Warnings = append(c.Warnings, "active or externally referenced content in "+name)
				}
				if facts.active && !containsString(c.AccessRestrictions, "active_content") {
					c.AccessRestrictions = append(c.AccessRestrictions, "active_content")
				}
			}
		}
		if resource != nil && resource.cover && resource.declaration == "" {
			declareCover(resource, entry.Path, coverID, pkg.Metas, documents, local)
		}
		seenSpine := map[string]bool{}
		visitedIndex := 0
		readableInPkg := 0
		for _, spine := range pkg.Spine {
			if !ids[spine.ID] {
				if skippedSpine == nil {
					return errors.New("EPUB spine references missing manifest item")
				}
				*skippedSpine++
				continue
			}
			readableInPkg++
			if seenSpine[spine.ID] {
				c.Warnings = append(c.Warnings, "repeated reading-order reference")
				c.AccessRestrictions = append(c.AccessRestrictions, "repeated_reading_order")
				continue
			}
			seenSpine[spine.ID] = true
			if visit != nil {
				d := documents[spine.ID]
				d.Members = members
				d.Index, d.Linear = visitedIndex, spine.Linear
				visitedIndex++
				if d.Media == "application/xhtml+xml" || d.Media == "text/html" {
					d.Data, err = readBounded(d.Path, 32<<20, &spineBytes)
					if err != nil {
						return err
					}
				}
				if err := visit(d); err != nil {
					return err
				}
			}
			if n, ok := text[spine.ID]; ok {
				c.EPUB.ReadingOrderDocuments++
				c.EPUB.TextCharacters += n
			}
		}
		if skippedSpine != nil && len(pkg.Spine) > 0 && readableInPkg == 0 {
			return errors.New("EPUB spine references only missing manifest items")
		}
		if nav != nil {
			if err := collectNavigation(files, entry.Path, data, documents, nav); err != nil {
				return err
			}
			nav.Pagination = append(nav.Pagination, collectPagination(entry.Path, data))
		}
	}
	if c.EPUB.TextCharacters == 0 {
		c.Warnings = append(c.Warnings, "no measured body text in HTML reading order; may be image-based or unsupported")
	}
	if c.EPUB.ReadingOrderDocuments > MaxContentEPUBUnits {
		c.EPUB.ContentReadability = fmt.Sprintf("no (%d reading-order documents > %d limit)", c.EPUB.ReadingOrderDocuments, MaxContentEPUBUnits)
	}
	c.EPUBPackage = "container_manifest_spine_checked"
	c.ContentReview = "limited_token_indicators_only"
	if resource != nil {
		if resource.cover && resource.name == "" {
			return nil
		}
		if containsString(c.EPUB.ObfuscatedFonts, resource.name) {
			return errObfuscatedFont
		}
		resource.data, err = member(files, resource.name, resource.limit)
		if err != nil {
			return err
		}
	}
	return nil
}

type opfIdentifier struct {
	ID       string `xml:"id,attr"`
	Scheme   string `xml:"scheme,attr"`
	SchemeNS string `xml:"http://www.idpf.org/2007/opf scheme,attr"`
	Value    string `xml:",chardata"`
}

func collectIdentifiers(existing []EPUBIdentifier, unique string, raw []opfIdentifier) ([]EPUBIdentifier, int) {
	omitted := 0
	unique = strings.TrimSpace(unique)
	if len(unique) > 200 || strings.ContainsAny(unique, "\x00\r\n") {
		unique = ""
	}
	for _, item := range raw {
		if len(existing) >= 32 {
			omitted++
			continue
		}
		scheme, ok := oneIdentifierScheme(item.Scheme, item.SchemeNS)
		value := strings.TrimSpace(item.Value)
		id := strings.TrimSpace(item.ID)
		if !ok || value == "" || len(value) > 1000 || strings.ContainsAny(value, "\x00\r\n") || len(id) > 200 || strings.ContainsAny(id, "\x00\r\n") {
			omitted++
			continue
		}
		existing = append(existing, EPUBIdentifier{Value: value, Scheme: scheme, PackageUnique: unique != "" && id == unique})
	}
	return existing, omitted
}

func oneIdentifierScheme(plain, namespaced string) (string, bool) {
	plain = strings.TrimSpace(plain)
	namespaced = strings.TrimSpace(namespaced)
	if len(plain) > 64 || len(namespaced) > 64 || strings.ContainsAny(plain, "\x00\r\n") || strings.ContainsAny(namespaced, "\x00\r\n") {
		return "", false
	}
	if plain != "" && namespaced != "" && !strings.EqualFold(plain, namespaced) {
		return "", false
	}
	if namespaced != "" {
		return namespaced, true
	}
	return plain, true
}

// OpenZIP opens the standard ZIP reader with a directory-read budget before
// allocation and a compressed-read budget that remains bound to every member
// reader for its lifetime. Callers select their existing operation's limits.
func OpenZIP(ctx context.Context, r io.ReaderAt, size int64, metadataBytes int, workBytes int64, maxMembers int) (*zip.Reader, error) {
	metadata := &metadataReader{r: r, ctx: ctx, remaining: metadataBytes, workRemaining: workBytes, limited: true, maxMembers: maxMembers}
	z, err := zip.NewReader(metadata, size)
	metadata.limited = false
	if z != nil && len(z.File) > maxMembers {
		return nil, errors.Join(ErrLimit, errors.New("ZIP member count outside limits"))
	}
	return z, err
}

type metadataReader struct {
	r             io.ReaderAt
	ctx           context.Context
	remaining     int
	workRemaining int64
	limited       bool
	maxMembers    int
}

func (r *metadataReader) ReadAt(p []byte, off int64) (int, error) {
	if r.ctx != nil {
		if err := r.ctx.Err(); err != nil {
			return 0, err
		}
	}
	if int64(len(p)) > r.workRemaining {
		return 0, errors.Join(ErrLimit, errors.New("ZIP compressed read budget exceeded"))
	}
	r.workRemaining -= int64(len(p))
	if r.limited {
		if len(p) > r.remaining {
			return 0, errors.Join(ErrLimit, errors.New("ZIP metadata read budget exceeded"))
		}
		r.remaining -= len(p)
	}
	n, err := r.r.ReadAt(p, off)
	// The standard reader's ZIP64 count can trigger preallocation before
	// directory reads spend their budget. Its fixed 56-byte end-record read
	// must pass the same member bound before those bytes reach the decoder.
	if r.limited && len(p) == 56 && n == 56 && string(p[:4]) == "PK\x06\x06" && binary.LittleEndian.Uint64(p[32:40]) > uint64(max(r.maxMembers, 0)) {
		return 0, errors.Join(ErrLimit, errors.New("ZIP64 declared member count exceeds limit"))
	}
	return n, err
}

// Validate all compressed ranges before opening a decompressor. Central-directory
// order is not physical order, and signed offsets must be checked before casts.
func compressedLayout(files []*zip.File, size int64) error {
	type interval struct{ start, end int64 }
	ranges := make([]interval, 0, len(files))
	var compressed uint64
	for _, f := range files {
		offset, err := f.DataOffset()
		if err != nil {
			return err
		}
		if offset < 0 || offset > size || f.CompressedSize64 > uint64(size-offset) || f.CompressedSize64 > 256<<20 || compressed > 256<<20-f.CompressedSize64 {
			return errors.Join(ErrLimit, errors.New("EPUB compressed ranges exceed asset or work limits"))
		}
		compressed += f.CompressedSize64
		ranges = append(ranges, interval{offset, offset + int64(f.CompressedSize64)})
	}
	sort.Slice(ranges, func(i, j int) bool { return ranges[i].start < ranges[j].start })
	for i := 1; i < len(ranges); i++ {
		if ranges[i].start < ranges[i-1].end || ranges[i].start == ranges[i-1].start {
			return errors.New("EPUB compressed member ranges overlap")
		}
	}
	return nil
}

// These are positive indicators and text measurements, not a sanitizer or a DOM
// security verdict. No member is rendered and no referenced URL is fetched.
func htmlFacts(data []byte) (int, bool, error) {
	return htmlFactsContext(context.Background(), data)
}

func htmlFactsContext(ctx context.Context, data []byte) (int, bool, error) {
	n, active, external, err := htmlPolicyContext(ctx, data)
	return n, active || external, err
}

func htmlPolicyContext(ctx context.Context, data []byte) (int, bool, bool, error) {
	return htmlDocumentPolicyContext(ctx, data, false)
}

func htmlDocumentPolicyContext(ctx context.Context, data []byte, xhtml bool) (int, bool, bool, error) {
	if !utf8.Valid(data) {
		return 0, false, false, errors.New("non-UTF-8 document is unsupported")
	}
	z := html.NewTokenizer(bytes.NewReader(data))
	z.SetMaxBuf(1 << 20)
	body, hidden, count, active := false, "", 0, false
	external := false
	for {
		if err := ctx.Err(); err != nil {
			return count, active, external, err
		}
		typ := z.Next()
		if typ == html.ErrorToken {
			if errors.Is(z.Err(), io.EOF) {
				if xhtml {
					// EPUB XHTML uses XML namespaces and empty-element syntax.
					// Keep the existing HTML text measurement, but do not let its
					// raw-text state hide XML elements, handlers, or URLs.
					xmlActive, xmlExternal, err := xhtmlPolicyIndicators(ctx, data)
					return count, active || xmlActive, external || xmlExternal, err
				}
				return count, active, external, nil
			}
			return count, active, external, z.Err()
		}
		token := z.Token()
		if typ == html.StartTagToken || typ == html.SelfClosingTagToken {
			switch token.Data {
			case "body":
				body = true
			case "script", "iframe", "object", "embed":
				active = true
			}
			if token.Data == "script" || token.Data == "style" {
				hidden = token.Data
			}
			for _, a := range token.Attr {
				v := strings.ToLower(strings.TrimSpace(a.Val))
				attribute := a.Key
				if !xhtml && strings.HasPrefix(attribute, "xlink:") {
					attribute = strings.TrimPrefix(attribute, "xlink:")
				}
				if strings.HasPrefix(a.Key, "on") || htmlActiveURL(token.Data, attribute, a.Val) {
					active = true
				}
				if (a.Key == "src" || a.Key == "data") && (strings.Contains(v, ":") || strings.HasPrefix(v, "//")) {
					external = true
				}
			}
		}
		if typ == html.EndTagToken {
			if token.Data == "body" {
				body = false
			}
			if token.Data == hidden {
				hidden = ""
			}
		}
		if typ == html.TextToken && body && hidden == "" {
			for _, r := range token.Data {
				if !unicode.IsSpace(r) {
					count++
				}
			}
		}
	}
}

// xhtmlPolicyIndicators uses the same standard XML decoder as the structured
// reader. Namespace aliases and self-closing raw-text elements must not hide
// active elements, event handlers, or external resource URLs. Invalid or
// over-budget XML is incomplete inspection, never evidence for checked
// publication. No entities are fetched.
func xhtmlPolicyIndicators(ctx context.Context, data []byte) (bool, bool, error) {
	z := xml.NewDecoder(bytes.NewReader(data))
	active, external, depth := false, false, 0
	for {
		if err := ctx.Err(); err != nil {
			return active, external, err
		}
		before := z.InputOffset()
		token, err := z.Token()
		if z.InputOffset()-before > 1<<20 {
			return active, external, ErrLimit
		}
		if errors.Is(err, io.EOF) {
			return active, external, nil
		}
		if err != nil {
			return active, external, err
		}
		switch token := token.(type) {
		case xml.StartElement:
			depth++
			if depth > 256 {
				return active, external, ErrLimit
			}
			switch strings.ToLower(token.Name.Local) {
			case "script", "iframe", "object", "embed":
				active = true
			}
			for _, a := range token.Attr {
				if a.Name.Space == "" {
					attrLower := strings.ToLower(a.Name.Local)
					if strings.HasPrefix(attrLower, "on") {
						active = true
					}
					if attrLower == "src" || attrLower == "data" {
						v := strings.ToLower(strings.TrimSpace(a.Value))
						if strings.Contains(v, ":") || strings.HasPrefix(v, "//") {
							external = true
						}
					}
				}
				if a.Name.Space == "" || a.Name.Space == "http://www.w3.org/1999/xlink" {
					active = htmlActiveURL(token.Name.Local, strings.ToLower(a.Name.Local), a.Value) || active
				}
			}
		case xml.EndElement:
			depth--
		}
	}
}

// HTMLActiveURL reports whether an attribute value uses an active URI scheme.
// It delegates to htmlActiveURL with a normalized attribute name.
func HTMLActiveURL(element, attribute, value string) bool {
	return htmlActiveURL(element, strings.ToLower(attribute), value)
}

// htmlActiveURL classifies a decoded attribute; it neither sanitizes nor follows
// it. URL parsing removes ASCII tabs/newlines and surrounding C0 controls before
// interpreting a scheme. Keep data images as unfetched resource evidence, rather
// than treating every data resource as executable navigation.
func htmlActiveURL(element, attribute, value string) bool {
	switch attribute {
	case "href", "src", "data":
	default:
		return false
	}
	value = strings.Map(func(r rune) rune {
		if r == '\t' || r == '\n' || r == '\r' {
			return -1
		}
		return r
	}, value)
	value = strings.TrimFunc(value, func(r rune) bool { return r <= 0x20 || unicode.IsSpace(r) })
	scheme, _, found := strings.Cut(value, ":")
	if !found {
		return false
	}
	switch strings.ToLower(scheme) {
	case "javascript", "vbscript":
		return true
	case "data":
		if i := strings.LastIndexByte(element, ':'); i >= 0 {
			element = element[i+1:]
		}
		if attribute == "href" && (strings.EqualFold(element, "image") || strings.EqualFold(element, "feImage")) {
			_, rest, _ := strings.Cut(value, ":")
			meta, _, hasComma := strings.Cut(rest, ",")
			if !hasComma {
				return true
			}
			mediaType, _, _ := strings.Cut(meta, ";")
			switch strings.ToLower(strings.TrimSpace(mediaType)) {
			case "image/png", "image/jpeg", "image/gif", "image/webp":
				return false
			default:
				return true
			}
		}
		return attribute == "href"
	}
	return false
}

// collectNavigation reads NAV and NCX members without changing package
// validation. Remote declarations are recorded and never fetched. An oversized
// member sets Problem and does not fail the EPUB.
func collectNavigation(files map[string]*zip.File, packagePath string, opf []byte, documents map[string]EPUBDocument, nav *EPUBNavigation) error {
	var doc struct {
		XMLName xml.Name `xml:"http://www.idpf.org/2007/opf package"`
		Items   []struct {
			ID         string `xml:"id,attr"`
			Href       string `xml:"href,attr"`
			Media      string `xml:"media-type,attr"`
			Properties string `xml:"properties,attr"`
		} `xml:"manifest>item"`
		Spine struct {
			TOC string `xml:"toc,attr"`
		} `xml:"spine"`
	}
	if err := xml.Unmarshal(opf, &doc); err != nil {
		nav.Sources = append(nav.Sources, EPUBNavSource{Package: packagePath, Problem: "package_navigation_unreadable"})
		return nil
	}
	tocID := strings.TrimSpace(doc.Spine.TOC)
	ids := map[string]bool{}
	for _, item := range doc.Items {
		ids[item.ID] = true
	}
	if tocID != "" && !ids[tocID] {
		nav.Sources = append(nav.Sources, EPUBNavSource{Package: packagePath, Kind: "ncx", Problem: "toc_attribute_missing_item"})
	}
	const maxNavSources = 16
	const maxNavBytes uint64 = 4 << 20
	var navBytes uint64
	seenNavCount, seenNCXCount := 0, 0
	cachedBodies := map[string][]byte{}
	for _, item := range doc.Items {
		navProp := false
		for _, property := range strings.Fields(item.Properties) {
			if property == "nav" {
				navProp = true
			}
		}
		ncx := item.Media == "application/x-dtbncx+xml" || (tocID != "" && item.ID == tocID && item.Media == "application/x-dtbncx+xml")
		// The spine toc attribute can name the NCX even when the media type is
		// the legacy one. A nav property is never treated as NCX.
		if tocID != "" && item.ID == tocID && !navProp {
			ncx = true
		}
		if !navProp && !ncx {
			continue
		}
		kind := "nav"
		if ncx && !navProp {
			kind = "ncx"
		}
		if len(nav.Sources) >= maxNavSources {
			nav.Sources = append(nav.Sources[:maxNavSources-1], EPUBNavSource{Package: packagePath, Kind: kind, Problem: "over_budget"})
			break
		}
		source := EPUBNavSource{Package: packagePath, Kind: kind, Path: item.Href, Media: item.Media}
		if strings.Contains(item.Href, ":") || strings.HasPrefix(item.Href, "//") {
			source.Problem = "external_not_fetched"
			nav.Sources = append(nav.Sources, source)
			continue
		}
		if kind == "nav" {
			seenNavCount++
		} else {
			seenNCXCount++
		}
		if (kind == "nav" && seenNavCount > 1) || (kind == "ncx" && seenNCXCount > 1) {
			// Retain the duplicate marker so callers still report ambiguity without
			// re-reading and retaining unbounded duplicate bodies.
			nav.Sources = append(nav.Sources, source)
			continue
		}
		path := documents[item.ID].Path
		if path != "" {
			source.Path = path
		}
		if body, ok := cachedBodies[source.Path]; ok {
			source.Data = body
			nav.Sources = append(nav.Sources, source)
			continue
		}
		remain := uint64(2 << 20)
		if navBytes >= maxNavBytes {
			source.Problem = "over_budget"
			nav.Sources = append(nav.Sources, source)
			continue
		}
		if maxNavBytes-navBytes < remain {
			remain = maxNavBytes - navBytes
		}
		body, err := member(files, source.Path, remain)
		if errors.Is(err, ErrLimit) {
			source.Problem = "over_budget"
			nav.Sources = append(nav.Sources, source)
			continue
		}
		if err != nil {
			return err
		}
		navBytes += uint64(len(body))
		cachedBodies[source.Path] = body
		source.Data = body
		nav.Sources = append(nav.Sources, source)
	}
	return nil
}

func member(files map[string]*zip.File, name string, limit uint64) ([]byte, error) {
	f := files[name]
	if f == nil {
		return nil, fmt.Errorf("EPUB member missing or too large: %q", name)
	}
	if f.Flags&0x1 != 0 {
		return nil, fmt.Errorf("encrypted EPUB ZIP member %q", name)
	}
	if f.UncompressedSize64 > limit {
		return nil, errors.Join(ErrLimit, fmt.Errorf("EPUB member too large: %q", name))
	}
	r, err := f.Open()
	if err != nil {
		return nil, err
	}
	b, readErr := io.ReadAll(io.LimitReader(r, int64(limit)+1))
	closeErr := r.Close()
	if readErr != nil {
		return nil, readErr
	}
	if uint64(len(b)) > limit {
		return nil, errors.Join(ErrLimit, fmt.Errorf("EPUB member too large: %q", name))
	}
	if uint64(len(b)) != f.UncompressedSize64 {
		return nil, fmt.Errorf("EPUB member length mismatch: %q", name)
	}
	if crc32.ChecksumIEEE(b) != f.CRC32 {
		return nil, fmt.Errorf("EPUB member failed CRC check: %q", name)
	}
	if closeErr != nil {
		return nil, closeErr
	}
	return b, nil
}

// collectPagination reads the package's declared pagination source. The
// package was already parsed; a value that does not parse is no declaration.
// At most 16 values of at most 1024 bytes each are kept.
func collectPagination(packagePath string, opf []byte) EPUBPagination {
	out := EPUBPagination{Package: packagePath}
	var pkg struct {
		Sources []struct {
			ID    string `xml:"id,attr"`
			Value string `xml:",chardata"`
		} `xml:"metadata>source"`
		Metas []struct {
			Refines  string `xml:"refines,attr"`
			Property string `xml:"property,attr"`
			Value    string `xml:",chardata"`
		} `xml:"metadata>meta"`
	}
	if xml.Unmarshal(opf, &pkg) != nil {
		return out
	}
	keep := func(list []string, value string) []string {
		value = strings.Join(strings.Fields(value), " ")
		if value == "" || len(value) > 1024 || len(list) >= 16 || !utf8.ValidString(value) {
			return list
		}
		return append(list, value)
	}
	pagination := map[string]bool{}
	for _, m := range pkg.Metas {
		switch {
		case m.Property == "source-of" && strings.TrimSpace(m.Value) == "pagination" && strings.HasPrefix(m.Refines, "#"):
			pagination[m.Refines[1:]] = true
		case m.Property == "pageBreakSource" || m.Property == "a11y:pageBreakSource":
			out.PageBreakSources = keep(out.PageBreakSources, m.Value)
		}
	}
	for _, s := range pkg.Sources {
		if s.ID != "" && pagination[s.ID] {
			out.Sources = keep(out.Sources, s.Value)
		}
	}
	return out
}
