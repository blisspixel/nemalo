# 0144: Optional offline FIPS 204 ML-DSA release verification profile

Date: 2026-12-25
Status: Accepted

## Context

Nemalo separates release transport integrity (`SHA256SUMS` downloaded alongside
archives), hosted CI build provenance (GitHub artifact attestations over SLSA,
[decision 0117](0117-attested-release-archives.md)), and candidate
self-update (`nemalo update`,
[decision 0115](0115-checksum-checked-self-update.md)). While
`SHA256SUMS` detects transit corruption relative to published release assets and
SLSA attestations record hosted builder identity, neither proves long-lived
owner authorization independent of GitHub hosting credentials, nor addresses
quantum-resistant long-horizon release trust anchors (issue 174).

## Decision

1. **Keep existing behavior unchanged when no trust bundle is configured:**
   - Installers (`install.sh` / `install.ps1`) and ordinary `nemalo update`
     invocations continue verifying `SHA256SUMS` without requiring online key
     servers, extra network requests, or embedded production keys.
   - EPUB DRM detection and all library/holding/archive formats are completely
     unrelated and unchanged.

2. **Add an opt-in offline FIPS 204 ML-DSA verification profile (`internal/release`):**
   - Use only Go standard library `crypto/mldsa` (FIPS 204 `ML-DSA-65` and
     `ML-DSA-87`, zero third-party dependencies) under domain-separated context
     `"nemalo-release-pq/1"`.
   - Define strict unknown-field-refusing schemas:
     - `nemalo-release-trust/1` (`TrustBundle`, `nemalo update --trust-bundle FILE`,
       loaded via `safeio.OpenResolvedRoot` and `safeio.OpenRegular` rejecting
       non-regular or symlinked leaf files): names `repo`, optional anti-rollback
       `min_version`, up to 32 `TrustedKey` entries (`key_id`, `algorithm`, base64
       `public_key`, UTC `not_before`/`not_after`, `revoked`), and up to 256
       `revoked_key_ids`.
     - `nemalo-release-sig/1` (`OwnerSignature`, detached release asset
       `<archive>.pqsig.json`): binds exact `repo`, bare `version`, `goos`,
       `goarch`, `archive`, `archive_sha256`, extracted `binary_sha256`,
       `key_id`, `algorithm`, and UTC `issued_at`.
   - Enforce verification strictly before replacing the target executable:
     missing signature (`ErrPQSignatureMissing`), invalid signature or bad schema
     (`ErrPQSignatureInvalid`), unknown key (`ErrPQKeyUnknown`), revoked key via
     `revoked_key_ids` or `key.revoked` (`ErrPQKeyRevoked`), outside validity
     window or expired key (`ErrPQKeyExpired`), repo/version/platform/digest
     mismatch (`ErrPQPayloadMismatch`), and downgrade below `min_version`
     (`ErrPQVersionDowngrade`) all abort before calling `Install`, leaving the
     existing binary and `.previous` backup untouched.

3. **Governance and qualification boundary:**
   - Cross-build qualification runs on all six native CI platforms (`linux`,
     `macos`, `windows` across `amd64` and `arm64`).
   - Adopting production offline owner keys, hardware/YubiKey/HSM custody, key
     ceremony, and publishing `.pqsig.json` assets on GitHub Releases remain an
     explicit maintainer governance step outside CI.

## Consequences

- Callers with an independently provisioned `nemalo-release-trust/1` bundle can
  verify exact platform binaries against offline ML-DSA keys prior to
  installation, support overlapping key rotation and revocation, and retain safe
  rollback on verification failure.
- Default `nemalo update` behavior and all library/archive verification gates stay
  unchanged until production release signing is separately enabled by the owner.
