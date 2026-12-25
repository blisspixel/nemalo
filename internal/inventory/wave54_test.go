package inventory

import (
	"context"
	"crypto/md5"
	"encoding/binary"
	"hash/crc32"
	"os"
	"path/filepath"
	"testing"
)

func TestWave54PAR2MissingFileDescAndPadBudget(t *testing.T) {
	dir := t.TempDir()
	// Verify a Main packet declaring a FileID with no FileDesc never reports "verified" or "no_declared_files".
	var body []byte
	body = binary.LittleEndian.AppendUint64(body, 64)
	body = binary.LittleEndian.AppendUint32(body, 1)
	missingID := make([]byte, 16)
	missingID[0] = 0xAA
	body = append(body, missingID...)
	pkt := buildPAR2Packet(par2MainType, make([]byte, 16), body)
	if err := os.WriteFile(filepath.Join(dir, "set.par2"), pkt, 0o600); err != nil {
		t.Fatal(err)
	}
	limits := Defaults()
	limits.PAR2 = true
	limits.VerifyPAR2 = true
	rep, err := Inspect(context.Background(), dir, limits)
	if err == nil {
		t.Fatal("expected incomplete inventory error")
	}
	if rep.PAR2 == nil || rep.PAR2.ProtectedData != "incomplete" || rep.Complete {
		t.Fatalf("expected incomplete when Main declares file with no FileDesc, got %+v complete=%t err=%v", rep.PAR2, rep.Complete, err)
	}

	// Padding budget: padZeros respects limits.TotalBytes.
	data := []byte("x")
	if err := os.WriteFile(filepath.Join(dir, "f.bin"), data, 0o600); err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	full := md5.Sum(data)
	first := md5.Sum(data)
	var sliceSpec [16]byte
	desc := PAR2Description{
		FileID:   "00000000000000000000000000000001",
		Name:     "f.bin",
		Bytes:    1,
		MD5:      hexBytes(full[:]),
		MD5First: hexBytes(first[:]),
	}
	smallLimits := Defaults()
	smallLimits.FileBytes = 4096
	smallLimits.TotalBytes = 100
	var out Report
	v, inc := verifyOneProtectedFile(context.Background(), root, "f.bin", desc, 4096, []par2SliceChecksum{{md5: sliceSpec, crc32: crc32.ChecksumIEEE(data)}}, smallLimits, &out)
	if !inc || v.Status != "not_verified" || v.Detail != "slice_padding_exceeds_verification_limit" {
		t.Fatalf("expected padding budget refusal, got status=%q detail=%q inc=%t", v.Status, v.Detail, inc)
	}
}

func buildPAR2Packet(kind string, setID, body []byte) []byte {
	total := uint64(64 + len(body))
	buf := make([]byte, total)
	copy(buf[0:8], "PAR2\x00PKT")
	binary.LittleEndian.PutUint64(buf[8:16], total)
	copy(buf[32:48], setID)
	copy(buf[48:64], kind)
	copy(buf[64:], body)
	sum := md5.Sum(buf[32:])
	copy(buf[16:32], sum[:])
	return buf
}

func hexBytes(b []byte) string {
	const hexd = "0123456789abcdef"
	out := make([]byte, len(b)*2)
	for i, c := range b {
		out[i*2] = hexd[c>>4]
		out[i*2+1] = hexd[c&0x0f]
	}
	return string(out)
}
