package release

import (
	"context"
	"crypto/mldsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func generateTestMLDSAKey(t *testing.T, alg string) *mldsa.PrivateKey {
	t.Helper()
	params, err := pqParams(alg)
	if err != nil {
		t.Fatal(err)
	}
	sk, err := mldsa.GenerateKey(params)
	if err != nil {
		t.Fatalf("mldsa.GenerateKey(%s) failed: %v", alg, err)
	}
	return sk
}

func makeTrustedKey(t *testing.T, keyID, alg string, sk *mldsa.PrivateKey, notBefore, notAfter time.Time, revoked bool) TrustedKey {
	t.Helper()
	return TrustedKey{
		KeyID:     keyID,
		Algorithm: alg,
		PublicKey: base64.StdEncoding.EncodeToString(sk.PublicKey().Bytes()),
		NotBefore: notBefore.UTC(),
		NotAfter:  notAfter.UTC(),
		Revoked:   revoked,
	}
}

func TestWave70PQMLDSASignVerifyRotationRevocationAndRollback(t *testing.T) {
	now := time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC)
	k1 := generateTestMLDSAKey(t, PQAlgMLDSA65)
	k2 := generateTestMLDSAKey(t, PQAlgMLDSA87)
	rogue := generateTestMLDSAKey(t, PQAlgMLDSA65)

	bundle := TrustBundle{
		Schema:     PQTrustBundleSchema,
		Repo:       "blisspixel/nemalo",
		MinVersion: "0.5.0",
		Keys: []TrustedKey{
			makeTrustedKey(t, "owner-k1-2026", PQAlgMLDSA65, k1, now.Add(-24*time.Hour), now.Add(30*24*time.Hour), false),
			makeTrustedKey(t, "owner-k2-2027", PQAlgMLDSA87, k2, now.Add(-1*time.Hour), now.Add(365*24*time.Hour), false),
		},
	}

	payload := SignedRelease{
		Schema:        PQSignatureSchema,
		Repo:          "blisspixel/nemalo",
		Version:       "0.6.0",
		GoOS:          runtime.GOOS,
		GoArch:        runtime.GOARCH,
		Archive:       "nemalo-0.6.0-" + runtime.GOOS + "-" + runtime.GOARCH + ".tar.gz",
		ArchiveSHA256: strings.Repeat("a", 64),
		BinarySHA256:  strings.Repeat("b", 64),
		IssuedAt:      now,
	}

	// 1. Both ML-DSA-65 and ML-DSA-87 sign/verify round-trips succeed, including JSON wire round-trip.
	for _, tc := range []struct {
		keyID string
		alg   string
		sk    *mldsa.PrivateKey
	}{
		{"owner-k1-2026", PQAlgMLDSA65, k1},
		{"owner-k2-2027", PQAlgMLDSA87, k2},
	} {
		sig, err := SignRelease(tc.sk, tc.keyID, payload)
		if err != nil {
			t.Fatalf("SignRelease(%s): %v", tc.alg, err)
		}
		raw, err := json.Marshal(sig)
		if err != nil {
			t.Fatal(err)
		}
		parsed, err := ParseOwnerSignature(raw)
		if err != nil {
			t.Fatalf("ParseOwnerSignature(%s): %v", tc.alg, err)
		}
		gotKey, err := VerifyOwnerSignature(bundle, &parsed, payload, now)
		if err != nil || gotKey.KeyID != tc.keyID || gotKey.Algorithm != tc.alg {
			t.Fatalf("VerifyOwnerSignature(%s) failed: got=%+v err=%v", tc.alg, gotKey, err)
		}
	}

	// 2. Key rotation + revocation: revoking k1 fails k1 while k2 still verifies.
	sigK1, err := SignRelease(k1, "owner-k1-2026", payload)
	if err != nil {
		t.Fatal(err)
	}
	sigK2, err := SignRelease(k2, "owner-k2-2027", payload)
	if err != nil {
		t.Fatal(err)
	}
	rotated := bundle
	rotated.RevokedKeyIDs = []string{"owner-k1-2026"}
	if _, err := VerifyOwnerSignature(rotated, &sigK1, payload, now); !errors.Is(err, ErrPQKeyRevoked) {
		t.Fatalf("expected ErrPQKeyRevoked via revoked_key_ids, got %v", err)
	}
	if _, err := VerifyOwnerSignature(rotated, &sigK2, payload, now); err != nil {
		t.Fatalf("expected rotated k2 to remain trusted, got %v", err)
	}
	rotatedFlag := bundle
	rotatedFlag.Keys = append([]TrustedKey(nil), bundle.Keys...)
	rotatedFlag.Keys[0].Revoked = true
	if _, err := VerifyOwnerSignature(rotatedFlag, &sigK1, payload, now); !errors.Is(err, ErrPQKeyRevoked) {
		t.Fatalf("expected ErrPQKeyRevoked via Key.Revoked, got %v", err)
	}

	// 3. Adversarial failure matrix.
	sigBadBytes := sigK1
	rawSig, _ := base64.StdEncoding.DecodeString(sigK1.Signature)
	rawSig[0] ^= 0xff
	sigBadBytes.Signature = base64.StdEncoding.EncodeToString(rawSig)

	sigWrongKey, _ := SignRelease(rogue, "rogue-key", payload)
	sigSpoofedID, _ := SignRelease(rogue, "owner-k1-2026", payload)
	sigWrongArch := sigK1
	sigWrongArch.Payload.GoArch = "ppc64le"
	sigWrongVer := sigK1
	sigWrongVer.Payload.Version = "0.5.9"

	bundleFloor := bundle
	bundleFloor.MinVersion = "0.6.1"

	for _, tc := range []struct {
		name    string
		b       TrustBundle
		sig     *OwnerSignature
		exp     SignedRelease
		at      time.Time
		wantErr error
	}{
		{"missing_sig", bundle, nil, payload, now, ErrPQSignatureMissing},
		{"tampered_sig_bytes", bundle, &sigBadBytes, payload, now, ErrPQSignatureInvalid},
		{"unknown_key", bundle, &sigWrongKey, payload, now, ErrPQKeyUnknown},
		{"spoofed_trusted_key_id", bundle, &sigSpoofedID, payload, now, ErrPQSignatureInvalid},
		{"wrong_platform", bundle, &sigWrongArch, payload, now, ErrPQPayloadMismatch},
		{"wrong_version_payload", bundle, &sigWrongVer, payload, now, ErrPQPayloadMismatch},
		{"tampered_binary_digest", bundle, &sigK1, func() SignedRelease { e := payload; e.BinarySHA256 = strings.Repeat("c", 64); return e }(), now, ErrPQPayloadMismatch},
		{"tampered_archive_digest", bundle, &sigK1, func() SignedRelease { e := payload; e.ArchiveSHA256 = strings.Repeat("d", 64); return e }(), now, ErrPQPayloadMismatch},
		{"wrong_repo", bundle, &sigK1, func() SignedRelease { e := payload; e.Repo = "other/repo"; return e }(), now, ErrPQPayloadMismatch},
		{"expired_key", bundle, &sigK1, payload, now.Add(40 * 24 * time.Hour), ErrPQKeyExpired},
		{"not_yet_valid_key", bundle, &sigK1, payload, now.Add(-48 * time.Hour), ErrPQKeyExpired},
		{"version_downgrade", bundleFloor, &sigK1, payload, now, ErrPQVersionDowngrade},
	} {
		if _, err := VerifyOwnerSignature(tc.b, tc.sig, tc.exp, tc.at); !errors.Is(err, tc.wantErr) {
			t.Fatalf("%s: got err=%v want %v", tc.name, err, tc.wantErr)
		}
	}
}

func TestWave70UpdateRejectsBadPQAndRetainsPriorAndRollbackWhileDefaultUnchanged(t *testing.T) {
	now := time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC)
	k1 := generateTestMLDSAKey(t, PQAlgMLDSA65)
	bundle := TrustBundle{
		Schema:     PQTrustBundleSchema,
		Repo:       "blisspixel/nemalo",
		MinVersion: "0.6.0",
		Keys: []TrustedKey{
			makeTrustedKey(t, "k1", PQAlgMLDSA65, k1, now.Add(-time.Hour), now.Add(24*time.Hour), false),
		},
	}

	goodPayload := []byte("verified-binary-0.6.0")
	goodBinSum := sha256.Sum256(goodPayload)
	archiveDir := t.TempDir()
	art, err := Archive(archiveDir, "0.6.0", Target{OS: runtime.GOOS, Arch: runtime.GOARCH}, goodPayload, []byte("license"), []byte("notices"))
	if err != nil {
		t.Fatal(err)
	}
	archiveBytes, err := os.ReadFile(filepath.Join(archiveDir, art.Name))
	if err != nil {
		t.Fatal(err)
	}

	validSig, err := SignRelease(k1, "k1", SignedRelease{
		Schema:        PQSignatureSchema,
		Repo:          "blisspixel/nemalo",
		Version:       "0.6.0",
		GoOS:          runtime.GOOS,
		GoArch:        runtime.GOARCH,
		Archive:       art.Name,
		ArchiveSHA256: art.SHA256,
		BinarySHA256:  hex.EncodeToString(goodBinSum[:]),
		IssuedAt:      now,
	})
	if err != nil {
		t.Fatal(err)
	}
	validSigJSON, _ := json.Marshal(validSig)

	mode := "valid"
	var sawSigRequest bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/SHA256SUMS"):
			fmt.Fprintf(w, "%s  %s\n", art.SHA256, art.Name)
		case strings.HasSuffix(r.URL.Path, "/"+art.Name):
			w.Write(archiveBytes)
		case strings.HasSuffix(r.URL.Path, "/"+SignatureAssetName(art.Name)):
			sawSigRequest = true
			switch mode {
			case "valid":
				w.Write(validSigJSON)
			case "missing":
				http.NotFound(w, r)
			case "stripped":
				w.Write([]byte(`{"schema":"` + PQSignatureSchema + `"}`))
			case "corrupt":
				w.Write([]byte(`not json`))
			case "tampered_sig":
				tampered := validSig
				tampered.Signature = base64.StdEncoding.EncodeToString([]byte("forged"))
				b, _ := json.Marshal(tampered)
				w.Write(b)
			}
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)

	src := &Source{API: srv.URL, Download: srv.URL, Repo: "blisspixel/nemalo", UserAgent: "test", Client: srv.Client()}

	// 1. Default update without TrustBundle makes zero PQ signature requests and installs identically.
	dir := t.TempDir()
	exe := filepath.Join(dir, "nemalo")
	if runtime.GOOS == "windows" {
		exe += ".exe"
	}
	if err := os.WriteFile(exe, []byte("prior-v0.5.0"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(PreviousPath(exe), []byte("older-v0.4.0"), 0o755); err != nil {
		t.Fatal(err)
	}
	rep, err := src.Run(context.Background(), Request{Current: "0.5.0", Target: exe, Version: "0.6.0"}, now)
	if err != nil || !rep.Changed || rep.OwnerVerification != "" || sawSigRequest {
		t.Fatalf("ordinary update altered or requested PQ sig: rep=%+v sawSig=%t err=%v", rep, sawSigRequest, err)
	}

	// Reset target executable to pre-install state and test strict rejection + safe retention.
	for _, badMode := range []struct {
		mode    string
		wantErr error
	}{
		{"missing", ErrPQSignatureMissing},
		{"stripped", ErrPQSignatureInvalid},
		{"corrupt", ErrPQSignatureInvalid},
		{"tampered_sig", ErrPQSignatureInvalid},
	} {
		mode = badMode.mode
		if err := os.WriteFile(exe, []byte("prior-v0.5.0"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(PreviousPath(exe), []byte("older-v0.4.0"), 0o755); err != nil {
			t.Fatal(err)
		}
		r, err := src.Run(context.Background(), Request{Current: "0.5.0", Target: exe, Version: "0.6.0", TrustBundle: &bundle}, now)
		if !errors.Is(err, badMode.wantErr) || r.Changed {
			t.Fatalf("mode %s should reject cleanly without replacing binary: rep=%+v err=%v", badMode.mode, r, err)
		}
		gotCur, _ := os.ReadFile(exe)
		gotPrev, _ := os.ReadFile(PreviousPath(exe))
		if string(gotCur) != "prior-v0.5.0" || string(gotPrev) != "older-v0.4.0" {
			t.Fatalf("mode %s mutated prior or previous executable: cur=%q prev=%q", badMode.mode, gotCur, gotPrev)
		}
	}

	// Downgrade below MinVersion must fail before installing.
	if err := os.WriteFile(exe, []byte("prior-v0.5.0"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := src.Run(context.Background(), Request{Current: "0.5.0", Target: exe, Version: "0.5.9", TrustBundle: &bundle}, now); !errors.Is(err, ErrPQVersionDowngrade) {
		t.Fatalf("expected downgrade rejection, got %v", err)
	}

	// Valid PQ signature installs cleanly and populates owner_verification fields, with working rollback.
	mode = "valid"
	sawSigRequest = false
	okRep, err := src.Run(context.Background(), Request{Current: "0.5.0", Target: exe, Version: "0.6.0", TrustBundle: &bundle}, now)
	if err != nil || !okRep.Changed || !sawSigRequest || okRep.OwnerVerification != "verified_mldsa" || okRep.OwnerAlgorithm != PQAlgMLDSA65 || okRep.OwnerKeyID != "k1" {
		t.Fatalf("verified PQ update failed: rep=%+v sawSig=%t err=%v", okRep, sawSigRequest, err)
	}
	gotInstalled, _ := os.ReadFile(exe)
	if string(gotInstalled) != string(goodPayload) {
		t.Fatalf("unexpected installed payload %q", gotInstalled)
	}
	rbRep, err := src.Run(context.Background(), Request{Current: "0.6.0", Target: exe, Rollback: true}, now)
	if err != nil || !rbRep.Changed {
		t.Fatalf("rollback failed: %+v err=%v", rbRep, err)
	}
	gotRolled, _ := os.ReadFile(exe)
	if string(gotRolled) != "prior-v0.5.0" {
		t.Fatalf("expected rolled back prior binary, got %q", gotRolled)
	}

	// Reject combining TrustBundle with Check or Rollback.
	for _, bad := range []Request{
		{Current: "0.5.0", Target: exe, Check: true, TrustBundle: &bundle},
		{Current: "0.5.0", Target: exe, Rollback: true, TrustBundle: &bundle},
	} {
		var ue UsageError
		if _, err := src.Run(context.Background(), bad, now); !errors.As(err, &ue) {
			t.Fatalf("expected UsageError for invalid combo %+v, got %v", bad, err)
		}
	}
}

func FuzzParseTrustBundleAndOwnerSignature(f *testing.F) {
	f.Add([]byte(`{"schema":"nemalo-release-trust/1","repo":"blisspixel/nemalo","keys":[]}`))
	f.Add([]byte(`{"schema":"nemalo-release-sig/1","payload":{"schema":"nemalo-release-sig/1"},"signature":"AA=="}`))
	f.Add([]byte(`{`))
	f.Fuzz(func(t *testing.T, data []byte) {
		_, _ = ParseTrustBundle(data)
		_, _ = ParseOwnerSignature(data)
	})
}

func TestWave70LoadTrustBundleFileGuards(t *testing.T) {
	dir := t.TempDir()
	sk := generateTestMLDSAKey(t, PQAlgMLDSA65)
	pubRaw := sk.PublicKey().Bytes()
	now := time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC)

	validBundle := TrustBundle{
		Schema: PQTrustBundleSchema,
		Repo:   "blisspixel/nemalo",
		Keys: []TrustedKey{
			{
				KeyID:     "k1",
				Algorithm: PQAlgMLDSA65,
				PublicKey: base64.StdEncoding.EncodeToString(pubRaw),
				NotBefore: now.Add(-time.Hour),
				NotAfter:  now.Add(24 * time.Hour),
			},
		},
	}
	rawValid, err := json.Marshal(validBundle)
	if err != nil {
		t.Fatal(err)
	}
	validPath := filepath.Join(dir, "trust-bundle.json")
	if err := os.WriteFile(validPath, rawValid, 0o600); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadTrustBundleFile(validPath)
	if err != nil || loaded.Repo != "blisspixel/nemalo" || len(loaded.Keys) != 1 {
		t.Fatalf("LoadTrustBundleFile valid regular file failed: %+v err=%v", loaded, err)
	}

	for _, badPath := range []string{"", "   ", filepath.Join(dir, "missing.json"), dir} {
		if _, err := LoadTrustBundleFile(badPath); err == nil {
			t.Fatalf("expected LoadTrustBundleFile(%q) failure", badPath)
		}
	}

	emptyPath := filepath.Join(dir, "empty.json")
	if err := os.WriteFile(emptyPath, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadTrustBundleFile(emptyPath); err == nil {
		t.Fatal("expected empty trust bundle file error")
	}

	oversizedPath := filepath.Join(dir, "oversized.json")
	if err := os.WriteFile(oversizedPath, make([]byte, maxTrustBundleBytes+1), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadTrustBundleFile(oversizedPath); err == nil {
		t.Fatal("expected oversized trust bundle file error")
	}

	linkPath := filepath.Join(dir, "link.json")
	if err := os.Symlink(validPath, linkPath); err == nil {
		if _, err := LoadTrustBundleFile(linkPath); err == nil {
			t.Fatal("expected symlink leaf trust bundle file to be rejected")
		}
	} else {
		t.Logf("symlink creation unavailable in this environment: %v", err)
	}
}

func TestWave71PQStrictJSONBase64AndPreFetchChecks(t *testing.T) {
	now := time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC)
	sk := generateTestMLDSAKey(t, PQAlgMLDSA65)
	pubRaw := sk.PublicKey().Bytes()
	pubB64 := base64.StdEncoding.EncodeToString(pubRaw)

	// Valid bundle & valid signed release for baseline mutation tests.
	bundle := TrustBundle{
		Schema: PQTrustBundleSchema,
		Repo:   "blisspixel/nemalo",
		Keys: []TrustedKey{
			{
				KeyID:     "k1",
				Algorithm: PQAlgMLDSA65,
				PublicKey: pubB64,
				NotBefore: now.Add(-time.Hour),
				NotAfter:  now.Add(24 * time.Hour),
			},
		},
	}
	payload := SignedRelease{
		Schema:        PQSignatureSchema,
		Repo:          "blisspixel/nemalo",
		Version:       "0.6.0",
		GoOS:          runtime.GOOS,
		GoArch:        runtime.GOARCH,
		Archive:       "nemalo_0.6.0_test.zip",
		ArchiveSHA256: strings.Repeat("a", 64),
		BinarySHA256:  strings.Repeat("b", 64),
		IssuedAt:      now,
	}
	sigDoc, err := SignRelease(sk, "k1", payload)
	if err != nil {
		t.Fatal(err)
	}
	rawSigDoc, err := json.Marshal(sigDoc)
	if err != nil {
		t.Fatal(err)
	}

	// 1. Reject duplicate keys, case-folded uppercase keys, invalid UTF-8, embedded
	// whitespace in base64, and non-strict base64 padding bits in TrustBundle.
	badBundles := []struct {
		name string
		raw  []byte
	}{
		{
			"duplicate_key_top",
			[]byte(fmt.Sprintf(`{"schema":%q,"repo":"blisspixel/nemalo","repo":"blisspixel/nemalo","keys":[{"key_id":"k1","algorithm":"ML-DSA-65","public_key":%q,"not_before":"2026-12-25T11:00:00Z","not_after":"2026-12-26T12:00:00Z"}]}`, PQTrustBundleSchema, pubB64)),
		},
		{
			"duplicate_key_nested_revoked",
			[]byte(fmt.Sprintf(`{"schema":%q,"repo":"blisspixel/nemalo","keys":[{"key_id":"k1","algorithm":"ML-DSA-65","public_key":%q,"not_before":"2026-12-25T11:00:00Z","not_after":"2026-12-26T12:00:00Z","revoked":true,"revoked":false}]}`, PQTrustBundleSchema, pubB64)),
		},
		{
			"uppercase_case_folded_key",
			[]byte(fmt.Sprintf(`{"schema":%q,"Repo":"blisspixel/nemalo","keys":[{"key_id":"k1","algorithm":"ML-DSA-65","public_key":%q,"not_before":"2026-12-25T11:00:00Z","not_after":"2026-12-26T12:00:00Z","Revoked":false}]}`, PQTrustBundleSchema, pubB64)),
		},
		{
			"invalid_utf8",
			[]byte("{\"schema\":\"nemalo-release-trust/1\",\"repo\":\"blisspixel/nemalo\xff\"}"),
		},
		{
			"public_key_embedded_newline",
			[]byte(fmt.Sprintf(`{"schema":%q,"repo":"blisspixel/nemalo","keys":[{"key_id":"k1","algorithm":"ML-DSA-65","public_key":%q,"not_before":"2026-12-25T11:00:00Z","not_after":"2026-12-26T12:00:00Z"}]}`, PQTrustBundleSchema, pubB64[:16]+"\n"+pubB64[16:])),
		},
		{
			"public_key_embedded_space",
			[]byte(fmt.Sprintf(`{"schema":%q,"repo":"blisspixel/nemalo","keys":[{"key_id":"k1","algorithm":"ML-DSA-65","public_key":%q,"not_before":"2026-12-25T11:00:00Z","not_after":"2026-12-26T12:00:00Z"}]}`, PQTrustBundleSchema, pubB64[:16]+" "+pubB64[16:])),
		},
	}
	for _, tc := range badBundles {
		if _, err := ParseTrustBundle(tc.raw); err == nil {
			t.Fatalf("ParseTrustBundle(%s) unexpectedly succeeded", tc.name)
		}
	}

	// Non-strict padding bit flip on a base64 public_key whose encoded length ends with '='.
	paddedKey := append([]byte(nil), pubRaw...)
	if len(paddedKey)%3 != 0 {
		// Standard ML-DSA-65 public key is 1952 bytes (1952 % 3 == 2 -> ends with '=').
		chars := []byte(pubB64)
		// Flip the last data char's unused pad bits without altering decoded bytes when non-strict.
		if idx := strings.IndexByte("ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/", chars[len(chars)-2]); idx >= 0 {
			chars[len(chars)-2] = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"[idx^1]
			badPadJSON := fmt.Sprintf(`{"schema":%q,"repo":"blisspixel/nemalo","keys":[{"key_id":"k1","algorithm":"ML-DSA-65","public_key":%q,"not_before":"2026-12-25T11:00:00Z","not_after":"2026-12-26T12:00:00Z"}]}`, PQTrustBundleSchema, string(chars))
			if _, err := ParseTrustBundle([]byte(badPadJSON)); err == nil {
				t.Fatal("ParseTrustBundle accepted non-canonical base64 trailing pad bits")
			}
		}
	}

	// 2. Reject duplicate keys, case-folded keys, invalid UTF-8, embedded newlines,
	// and non-strict base64 padding in OwnerSignature.
	dupSig := strings.Replace(string(rawSigDoc), `"signature":`, `"signature":"AA==","signature":`, 1)
	if _, err := ParseOwnerSignature([]byte(dupSig)); err == nil {
		t.Fatal("ParseOwnerSignature accepted duplicate JSON key")
	}
	caseSig := strings.Replace(string(rawSigDoc), `"signature":`, `"Signature":`, 1)
	if _, err := ParseOwnerSignature([]byte(caseSig)); err == nil {
		t.Fatal("ParseOwnerSignature accepted uppercase case-folded JSON key")
	}
	if _, err := ParseOwnerSignature([]byte("{\"schema\":\"nemalo-release-sig/1\xff\"}")); err == nil {
		t.Fatal("ParseOwnerSignature accepted invalid UTF-8")
	}
	wsSigDoc := sigDoc
	wsSigDoc.Signature = sigDoc.Signature[:20] + "\n" + sigDoc.Signature[20:]
	if _, err := VerifyOwnerSignature(bundle, &wsSigDoc, sigDoc.Payload, now); !errors.Is(err, ErrPQSignatureInvalid) {
		t.Fatalf("VerifyOwnerSignature should reject whitespace in base64 signature, got %v", err)
	}
	nonStrictSig := sigDoc
	nonStrictSig.Signature = "AB=="
	if _, err := VerifyOwnerSignature(bundle, &nonStrictSig, sigDoc.Payload, now); !errors.Is(err, ErrPQSignatureInvalid) {
		t.Fatalf("VerifyOwnerSignature should reject non-strict base64 signature padding bits, got %v", err)
	}

	// 3. Source.Run must validate trustBundle and Repo BEFORE downloading any archive.
	sawDownload := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sawDownload = true
		http.NotFound(w, r)
	}))
	defer srv.Close()

	src := Source{
		API:      srv.URL,
		Download: srv.URL,
		Repo:     "blisspixel/nemalo",
		Client:   srv.Client(),
	}
	exe := filepath.Join(t.TempDir(), "nemalo")
	if runtime.GOOS == "windows" {
		exe += ".exe"
	}
	if err := os.WriteFile(exe, []byte("prior-v0.5.0"), 0o755); err != nil {
		t.Fatal(err)
	}

	wrongRepoBundle := bundle
	wrongRepoBundle.Repo = "other/fork"
	if _, err := src.Run(context.Background(), Request{Current: "0.5.0", Target: exe, Version: "0.6.0", TrustBundle: &wrongRepoBundle}, now); !errors.Is(err, ErrPQPayloadMismatch) {
		t.Fatalf("expected ErrPQPayloadMismatch for wrong repo before download, got %v", err)
	}
	if sawDownload {
		t.Fatal("Source.Run attempted archive download despite mismatched TrustBundle repo")
	}

	malformedBundle := TrustBundle{Schema: "wrong/1", Repo: "blisspixel/nemalo"}
	if _, err := src.Run(context.Background(), Request{Current: "0.5.0", Target: exe, Version: "0.6.0", TrustBundle: &malformedBundle}, now); err == nil {
		t.Fatal("expected malformed TrustBundle rejection before download")
	}
	if sawDownload {
		t.Fatal("Source.Run attempted archive download despite malformed TrustBundle")
	}
}
