# 0127: Opt-in read-only PAR2 protected-file verification

Date: 2026-12-16
Status: Accepted

## Context

Decision 0059 added `nemalo inspect DIRECTORY --par2` to inventory PAR2 packet
headers, declared sets, main packets, file descriptions, and creator packets
without opening protected files or checking recovery capacity. Users inspecting
untrusted download folders containing PAR2 sets often need to know whether the
companion data files actually match their declared sizes, first-16-KiB MD5,
whole-file MD5, and Input File Slice Checksum (IFSC) slice digests before
deciding whether to import or keep the folder.

At the same time, PAR2 declarations come from untrusted input: declared
filenames can attempt directory traversal, reference symlinks, or span outside
the explicit root, and verification must never repair, overwrite, or grant
cleanup or publication authority.

## Decision

Add an explicit, strictly read-only verification opt-in (`Limits.VerifyPAR2`,
CLI flag `nemalo inspect DIRECTORY --par2 --verify-par2`):

1. **Explicit opt-in and prerequisite:** `--verify-par2` requires `--par2`
   (refused with exit code 2 without `--par2`). Ordinary `inspect` and
   `inspect --par2` remain byte-identical in behavior: `inspect --par2` keeps
   `scope: "packet_metadata_only"` and `protected_data: "not_verified"`.
2. **Bounded IFSC parsing:** When `VerifyPAR2` is enabled, `inspectPAR2` also
   reads and packet-checksum-verifies `PAR 2.0\x00IFSC\x00\x00\x00\x00` packet
   bodies up to 1 MiB per packet under the existing `par2FileBytes`,
   `par2TotalBytes`, and `Limits.TotalBytes` budgets. Parity (`RecvSlic`)
   packet bodies remain unread and `recoverability` remains `"not_assessed"`.
3. **Single-directory containment and safe opens:** Declared filenames from
   verified `FileDesc` packets are validated strictly as plain basenames with
   valid UTF-8 and no path separators, drive prefixes, control characters, or
   parent references (`.` / `..`). Unsafe names are recorded as
   `unsafe_declared_name` and never opened. Valid basenames are matched only
   against regular files already enumerated in the same relative directory as
   the PAR2 set's `.par2` files, opened strictly through `safeio.OpenRegular`
   on the bound `*os.Root` with before/after `Stat()` identity, size, and
   modification-time checks.
4. **Pure-Go verification and honest status reporting:** Each opened file is
   streamed under `Limits.FileBytes`, `Limits.TotalBytes`, and the inspection
   deadline to verify:
   - exact byte size against `declared_bytes`,
   - MD5 of the first 16 KiB against `declared_md5_first_16k`,
   - whole-file MD5 against `declared_md5`, and
   - when matching IFSC entries and an unambiguous `Main` `slice_bytes` exist,
     each slice's MD5 and IEEE CRC32 (with PAR 2.0 zero-padding on the final
     partial slice), reporting `slices_total`, `slices_matched`, and
     `slices_damaged`.
   MD5 and CRC32 remain PAR2 format checksums only, never security or library
   identities.
5. **Additive contract fields:** `PAR2Set` adds optional
   `file_verifications` (`[]PAR2FileVerification`, `omitempty`), updated in
   `internal/contract/testdata/fields.txt`. `PAR2Report.Scope` becomes
   `"packet_metadata_and_file_verification"` and `PAR2Report.ProtectedData`
   reports `"verified"`, `"damaged_or_missing"`, `"incomplete"`, or
   `"no_declared_files"`.
6. **Zero mutation or cleanup authority:** Verification writes nothing,
   performs no parity repair, does not invoke external tools, and does not
   change ingest or cleanup proofs. Recovery files remain preserved.

## Consequences

- Users can verify PAR2-protected download folders completely offline in pure
  Go without installing external parity tools or risking path-traversal opens.
- Existing `inspect` and `inspect --par2` JSON outputs and tests stay
  unchanged (`file_verifications` is omitted when `VerifyPAR2` is false).
- Optional PAR2 repair remains deferred to a separate future decision.
