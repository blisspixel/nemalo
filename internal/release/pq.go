package release

import (
	"bytes"
	"crypto/mldsa"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/blisspixel/nemalo/internal/safeio"
)

const (
	// PQTrustBundleSchema identifies the signed owner trust configuration for
	// optional offline post-quantum release verification (decision 0144).
	PQTrustBundleSchema = "nemalo-release-trust/1"
	// PQSignatureSchema identifies a detached FIPS 204 ML-DSA release signature.
	PQSignatureSchema = "nemalo-release-sig/1"
	// PQSignatureContext domain-separates Nemalo ML-DSA release signatures.
	PQSignatureContext = "nemalo-release-pq/1"

	PQAlgMLDSA65 = "ML-DSA-65"
	PQAlgMLDSA87 = "ML-DSA-87"

	maxTrustBundleBytes = 256 << 10
	maxOwnerSigBytes    = 64 << 10
	maxTrustedKeys      = 32
	maxRevokedKeys      = 256
)

var (
	ErrPQSignatureMissing = errors.New("post-quantum release signature is missing")
	ErrPQSignatureInvalid = errors.New("post-quantum release signature is invalid")
	ErrPQKeyUnknown       = errors.New("post-quantum release signing key is not in trust bundle")
	ErrPQKeyRevoked       = errors.New("post-quantum release signing key has been revoked")
	ErrPQKeyExpired       = errors.New("post-quantum release signing key is outside its validity window")
	ErrPQPayloadMismatch  = errors.New("post-quantum release signature metadata does not match candidate asset")
	ErrPQVersionDowngrade = errors.New("release version is below trust bundle minimum version floor")
)

// TrustBundle defines an independently provisioned owner trust anchor profile
// for offline post-quantum verification of Nemalo release binaries.
type TrustBundle struct {
	Schema        string       `json:"schema"`
	Repo          string       `json:"repo"`
	MinVersion    string       `json:"min_version,omitempty"`
	Keys          []TrustedKey `json:"keys"`
	RevokedKeyIDs []string     `json:"revoked_key_ids,omitempty"`
}

// TrustedKey is one versioned, bounded-lifetime FIPS 204 ML-DSA public key.
type TrustedKey struct {
	KeyID     string    `json:"key_id"`
	Algorithm string    `json:"algorithm"`
	PublicKey string    `json:"public_key"`
	NotBefore time.Time `json:"not_before"`
	NotAfter  time.Time `json:"not_after"`
	Revoked   bool      `json:"revoked,omitempty"`
}

// SignedRelease binds one owner-signed release binary to exact release,
// platform, archive digest, binary digest, key identity, and timestamp facts.
type SignedRelease struct {
	Schema        string    `json:"schema"`
	Repo          string    `json:"repo"`
	Version       string    `json:"version"`
	GoOS          string    `json:"goos"`
	GoArch        string    `json:"goarch"`
	Archive       string    `json:"archive"`
	ArchiveSHA256 string    `json:"archive_sha256"`
	BinarySHA256  string    `json:"binary_sha256"`
	KeyID         string    `json:"key_id"`
	Algorithm     string    `json:"algorithm"`
	IssuedAt      time.Time `json:"issued_at"`
}

// OwnerSignature is a detached FIPS 204 ML-DSA signature document published as
// <archive>.pqsig.json alongside a release archive.
type OwnerSignature struct {
	Schema    string        `json:"schema"`
	Payload   SignedRelease `json:"payload"`
	Signature string        `json:"signature"`
}

// SignatureAssetName returns the detached signature asset filename for an archive.
func SignatureAssetName(archiveName string) string {
	return archiveName + ".pqsig.json"
}

// ParseTrustBundle strictly decodes and validates an offline PQ trust bundle.
func ParseTrustBundle(data []byte) (TrustBundle, error) {
	if len(data) == 0 || len(data) > maxTrustBundleBytes {
		return TrustBundle{}, errors.New("trust bundle size outside limits")
	}
	var b TrustBundle
	if err := decodeStrictJSON(data, &b); err != nil {
		return TrustBundle{}, fmt.Errorf("invalid trust bundle: %w", err)
	}
	if err := validateTrustBundle(b); err != nil {
		return TrustBundle{}, err
	}
	return b, nil
}

// LoadTrustBundleFile safely reads and validates a trust bundle from a regular
// file without following a symlink leaf.
func LoadTrustBundleFile(path string) (TrustBundle, error) {
	if strings.TrimSpace(path) == "" {
		return TrustBundle{}, errors.New("trust bundle path must not be empty")
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return TrustBundle{}, err
	}
	root, err := safeio.OpenResolvedRoot(filepath.Dir(abs))
	if err != nil {
		return TrustBundle{}, fmt.Errorf("open trust bundle folder: %w", err)
	}
	defer root.Close()
	base := filepath.Base(abs)
	info, err := root.Lstat(base)
	if err != nil {
		return TrustBundle{}, err
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
		return TrustBundle{}, errors.New("trust bundle must be a regular non-link file")
	}
	if info.Size() <= 0 || info.Size() > maxTrustBundleBytes {
		return TrustBundle{}, errors.New("trust bundle size outside limits")
	}
	f, err := safeio.OpenRegular(root, base, info, os.O_RDONLY)
	if err != nil {
		return TrustBundle{}, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxTrustBundleBytes+1))
	if err != nil {
		return TrustBundle{}, err
	}
	if int64(len(data)) != info.Size() || int64(len(data)) > maxTrustBundleBytes || !utf8.Valid(data) {
		return TrustBundle{}, errors.New("trust bundle is unreadable, changed while reading, outside size limits, or invalid UTF-8")
	}
	return ParseTrustBundle(data)
}

// ParseOwnerSignature strictly decodes a detached PQ release signature file.
func ParseOwnerSignature(data []byte) (OwnerSignature, error) {
	if len(data) == 0 || len(data) > maxOwnerSigBytes {
		return OwnerSignature{}, fmt.Errorf("%w: size outside limits", ErrPQSignatureInvalid)
	}
	var s OwnerSignature
	if err := decodeStrictJSON(data, &s); err != nil {
		return OwnerSignature{}, fmt.Errorf("%w: %v", ErrPQSignatureInvalid, err)
	}
	if s.Schema != PQSignatureSchema || s.Payload.Schema != PQSignatureSchema {
		return OwnerSignature{}, fmt.Errorf("%w: unexpected schema", ErrPQSignatureInvalid)
	}
	return s, nil
}

// SignRelease signs payload deterministically under PQSignatureContext using sk.
// No production keys live in the repository; this supports offline signing and tests.
func SignRelease(sk *mldsa.PrivateKey, keyID string, payload SignedRelease) (OwnerSignature, error) {
	if sk == nil {
		return OwnerSignature{}, errors.New("missing ML-DSA signing key")
	}
	if !validKeyID(keyID) {
		return OwnerSignature{}, errors.New("invalid signing key_id")
	}
	alg, err := pqAlgorithmName(sk.PublicKey().Parameters())
	if err != nil {
		return OwnerSignature{}, err
	}
	if !validRepo(payload.Repo) || !Valid(payload.Version) || payload.GoOS == "" || payload.GoArch == "" || payload.Archive == "" || !validDigest64(payload.ArchiveSHA256) || !validDigest64(payload.BinarySHA256) || payload.IssuedAt.IsZero() {
		return OwnerSignature{}, errors.New("incomplete signed release payload")
	}
	payload.Schema = PQSignatureSchema
	payload.Version = Bare(payload.Version)
	payload.KeyID = keyID
	payload.Algorithm = alg
	payload.IssuedAt = payload.IssuedAt.UTC()
	canonical, err := json.Marshal(payload)
	if err != nil {
		return OwnerSignature{}, err
	}
	sigBytes, err := sk.SignDeterministic(canonical, &mldsa.Options{Context: PQSignatureContext})
	if err != nil {
		return OwnerSignature{}, err
	}
	return OwnerSignature{
		Schema:    PQSignatureSchema,
		Payload:   payload,
		Signature: base64.StdEncoding.EncodeToString(sigBytes),
	}, nil
}

// VerifyOwnerSignature enforces bundle validity, version floor, key presence,
// revocation, validity window, exact candidate binding, and FIPS 204 ML-DSA
// verification before returning the verified TrustedKey.
func VerifyOwnerSignature(bundle TrustBundle, sig *OwnerSignature, expected SignedRelease, now time.Time) (TrustedKey, error) {
	if err := validateTrustBundle(bundle); err != nil {
		return TrustedKey{}, err
	}
	if !validRepo(expected.Repo) || expected.Repo != bundle.Repo {
		return TrustedKey{}, fmt.Errorf("%w: repository mismatch", ErrPQPayloadMismatch)
	}
	if !Valid(expected.Version) {
		return TrustedKey{}, fmt.Errorf("%w: invalid candidate version", ErrPQPayloadMismatch)
	}
	targetVersion := Bare(expected.Version)
	if bundle.MinVersion != "" {
		cmp, err := Compare(targetVersion, bundle.MinVersion)
		if err != nil || cmp < 0 {
			return TrustedKey{}, fmt.Errorf("%w: target %s < floor %s", ErrPQVersionDowngrade, targetVersion, Bare(bundle.MinVersion))
		}
	}
	if sig == nil {
		return TrustedKey{}, ErrPQSignatureMissing
	}
	if sig.Schema != PQSignatureSchema || sig.Payload.Schema != PQSignatureSchema {
		return TrustedKey{}, fmt.Errorf("%w: unexpected schema", ErrPQSignatureInvalid)
	}
	if !validKeyID(sig.Payload.KeyID) {
		return TrustedKey{}, ErrPQKeyUnknown
	}
	if slices.Contains(bundle.RevokedKeyIDs, sig.Payload.KeyID) {
		return TrustedKey{}, ErrPQKeyRevoked
	}
	var matched TrustedKey
	found := false
	for _, k := range bundle.Keys {
		if k.KeyID == sig.Payload.KeyID {
			matched = k
			found = true
			break
		}
	}
	if !found {
		return TrustedKey{}, ErrPQKeyUnknown
	}
	if matched.Revoked {
		return TrustedKey{}, ErrPQKeyRevoked
	}
	if now.IsZero() {
		now = time.Now().UTC()
	}
	if now.Before(matched.NotBefore) || now.After(matched.NotAfter) {
		return TrustedKey{}, ErrPQKeyExpired
	}
	if sig.Payload.IssuedAt.IsZero() || sig.Payload.IssuedAt.Before(matched.NotBefore) || sig.Payload.IssuedAt.After(matched.NotAfter) {
		return TrustedKey{}, ErrPQKeyExpired
	}
	if sig.Payload.Algorithm != matched.Algorithm {
		return TrustedKey{}, fmt.Errorf("%w: algorithm mismatch", ErrPQPayloadMismatch)
	}
	if sig.Payload.Repo != expected.Repo ||
		sig.Payload.Version != targetVersion ||
		sig.Payload.GoOS != expected.GoOS ||
		sig.Payload.GoArch != expected.GoArch ||
		sig.Payload.Archive != expected.Archive ||
		!validDigest64(sig.Payload.ArchiveSHA256) ||
		!validDigest64(sig.Payload.BinarySHA256) ||
		sig.Payload.ArchiveSHA256 != expected.ArchiveSHA256 ||
		sig.Payload.BinarySHA256 != expected.BinarySHA256 {
		return TrustedKey{}, ErrPQPayloadMismatch
	}
	params, err := pqParams(matched.Algorithm)
	if err != nil {
		return TrustedKey{}, fmt.Errorf("%w: %v", ErrPQSignatureInvalid, err)
	}
	rawPub, err := decodeStrictBase64(matched.PublicKey)
	if err != nil {
		return TrustedKey{}, fmt.Errorf("%w: bad public key encoding", ErrPQSignatureInvalid)
	}
	pk, err := mldsa.NewPublicKey(params, rawPub)
	if err != nil {
		return TrustedKey{}, fmt.Errorf("%w: invalid public key", ErrPQSignatureInvalid)
	}
	sigBytes, err := decodeStrictBase64(sig.Signature)
	if err != nil || len(sigBytes) == 0 {
		return TrustedKey{}, fmt.Errorf("%w: bad signature encoding", ErrPQSignatureInvalid)
	}
	canonicalPayload := sig.Payload
	canonicalPayload.IssuedAt = canonicalPayload.IssuedAt.UTC()
	msg, err := json.Marshal(canonicalPayload)
	if err != nil {
		return TrustedKey{}, fmt.Errorf("%w: marshal payload", ErrPQSignatureInvalid)
	}
	if err := mldsa.Verify(pk, msg, sigBytes, &mldsa.Options{Context: PQSignatureContext}); err != nil {
		return TrustedKey{}, fmt.Errorf("%w: %v", ErrPQSignatureInvalid, err)
	}
	return matched, nil
}

func validateTrustBundle(b TrustBundle) error {
	if b.Schema != PQTrustBundleSchema {
		return errors.New("unsupported trust bundle schema")
	}
	if !validRepo(b.Repo) {
		return errors.New("trust bundle repo must be owner/name")
	}
	if b.MinVersion != "" && !Valid(b.MinVersion) {
		return errors.New("trust bundle min_version is invalid")
	}
	if len(b.Keys) == 0 || len(b.Keys) > maxTrustedKeys {
		return errors.New("trust bundle keys count outside bounds")
	}
	if len(b.RevokedKeyIDs) > maxRevokedKeys {
		return errors.New("trust bundle revoked_key_ids count outside bounds")
	}
	for _, rid := range b.RevokedKeyIDs {
		if !validKeyID(rid) {
			return errors.New("invalid key_id in revoked_key_ids")
		}
	}
	seen := make(map[string]bool, len(b.Keys))
	for _, k := range b.Keys {
		if !validKeyID(k.KeyID) || seen[k.KeyID] {
			return errors.New("trust bundle contains missing or duplicate key_id")
		}
		seen[k.KeyID] = true
		params, err := pqParams(k.Algorithm)
		if err != nil {
			return err
		}
		raw, err := decodeStrictBase64(k.PublicKey)
		if err != nil {
			return errors.New("invalid base64 public_key in trust bundle")
		}
		if _, err := mldsa.NewPublicKey(params, raw); err != nil {
			return errors.New("invalid ML-DSA public_key encoding in trust bundle")
		}
		if k.NotBefore.IsZero() || k.NotAfter.IsZero() || !k.NotAfter.After(k.NotBefore) {
			return errors.New("trust bundle key validity window is invalid")
		}
	}
	return nil
}

func decodeStrictJSON(data []byte, dest any) error {
	if !utf8.Valid(data) {
		return errors.New("JSON document is not valid UTF-8")
	}
	if err := uniqueLowerJSONKeys(data); err != nil {
		return err
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dest); err != nil {
		return err
	}
	var extra any
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		return errors.New("trailing data after JSON document")
	}
	return nil
}

func uniqueLowerJSONKeys(data []byte) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	var walk func(depth int) error
	walk = func(depth int) error {
		if depth > 16 {
			return errors.New("JSON nests too deeply")
		}
		tok, err := dec.Token()
		if err != nil {
			return err
		}
		switch tok {
		case json.Delim('{'):
			seen := map[string]bool{}
			for dec.More() {
				key, err := dec.Token()
				if err != nil {
					return err
				}
				name, ok := key.(string)
				if !ok {
					return errors.New("expected JSON object key")
				}
				if !isLowerASCIIJSONKey(name) {
					return fmt.Errorf("JSON object key %q must be lowercase ASCII", name)
				}
				if seen[name] {
					return fmt.Errorf("JSON object key %q appears twice", name)
				}
				seen[name] = true
				if err := walk(depth + 1); err != nil {
					return err
				}
			}
			_, err = dec.Token()
			return err
		case json.Delim('['):
			for dec.More() {
				if err := walk(depth + 1); err != nil {
					return err
				}
			}
			_, err = dec.Token()
			return err
		}
		return nil
	}
	if err := walk(0); err != nil {
		return err
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return errors.New("trailing data after JSON document")
	}
	return nil
}

func decodeStrictBase64(s string) ([]byte, error) {
	if s == "" || strings.ContainsAny(s, " \t\r\n") {
		return nil, errors.New("base64 string must be non-empty without whitespace")
	}
	return base64.StdEncoding.Strict().DecodeString(s)
}

func pqParams(alg string) (mldsa.Parameters, error) {
	switch alg {
	case PQAlgMLDSA65:
		return mldsa.MLDSA65(), nil
	case PQAlgMLDSA87:
		return mldsa.MLDSA87(), nil
	default:
		return mldsa.Parameters{}, fmt.Errorf("unsupported PQ algorithm %q", alg)
	}
}

func pqAlgorithmName(params mldsa.Parameters) (string, error) {
	switch params {
	case mldsa.MLDSA65():
		return PQAlgMLDSA65, nil
	case mldsa.MLDSA87():
		return PQAlgMLDSA87, nil
	default:
		return "", fmt.Errorf("unsupported ML-DSA parameters %v", params)
	}
}

func validRepo(r string) bool {
	owner, name, ok := strings.Cut(r, "/")
	if !ok || owner == "" || name == "" || strings.Contains(name, "/") {
		return false
	}
	return !strings.ContainsAny(r, " \t\r\n\x00") && len(r) <= 200
}

func validKeyID(id string) bool {
	if len(id) == 0 || len(id) > 128 {
		return false
	}
	for i := 0; i < len(id); i++ {
		if id[i] <= 0x20 || id[i] >= 0x7f {
			return false
		}
	}
	return true
}

func validDigest64(sum string) bool {
	return len(sum) == 64 && strings.Trim(sum, "0123456789abcdef") == ""
}

func isLowerASCIIJSONKey(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 || (s[i] >= 'A' && s[i] <= 'Z') {
			return false
		}
	}
	return true
}
