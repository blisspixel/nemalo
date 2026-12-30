# Release process

Releases are versioned builds of the current library. A tag records the commit
that was tested. Release notes name what that build does, which checks ran,
and what remains on the roadmap.

## Verification and packaging

1. Update the changelog, capability docs, roadmap, `internal/cli.Version`,
   the default fallback version in `internal/rpc/server.go`, and the `version`
   in both plugin manifests under `plugins/nemalo/` (a test requires them to
   match).
2. Run `go run ./cmd/verify`, native `go test -race ./...`, relevant live smokes,
   documentation checks, and adversarial review for consequential changes.
3. Commit the reviewed source and require the actual main CI run to pass on Linux,
   macOS, and Windows. Do not publish while a relevant job remains queued or failed.
   At that commit, dispatch `installed-tools.yml` and `fuzz.yml` (every parser
   fuzz target, two minutes each by default) and require both to pass; read
   their logs rather than relying on the status alone.
   A later push or dispatch on the same ref queues behind that run. It does not
   cancel it. A cancelled run is not a pass
   ([decision 0116](decisions/0116-release-gate-runs-are-not-cancelled.md)).
4. From the clean committed checkout, run:

   ```sh
   go run ./cmd/package
   ```

   The default output is `dist/<version>`. Pushing a `v*` tag runs
   `release.yml` on that commit. The same workflow can be dispatched before
   the tag exists. It packages the checkout, attests the six archives and
   `SHA256SUMS`, and uploads those files with `BUILD.txt` as a workflow
   artifact. It does not create or publish a release
   ([decision 0117](decisions/0117-attested-release-archives.md)).

5. Download that artifact when the workflow has finished. Compare its
   `SHA256SUMS` and `BUILD.txt` with the local package. Verify `BUILD.txt`
   against the intended full commit. Verify every checksum, extract and
   smoke the native archive, and check embedded Go build/VCS metadata.
   Read `USAGE.txt` from the extracted archive. Run its help and doctor
   commands from that directory and check its guide URL against the tag.
   Do this before creating the GitHub release. An immutable release cannot
   have its assets replaced, so a digest mismatch stops the publish.
   Publish the attested bytes: create the matching version tag if it is not
   already pushed, and upload the six archives, `SHA256SUMS`, and
   `BUILD.txt` with explicit release notes. Publishing stays a separate
   maintainer step.

6. Confirm the published tag targets the tested commit and the published
   assets match the attested checksums.
   `gh attestation verify ARCHIVE --repo blisspixel/nemalo` checks one
   published archive. Review tag-triggered CI as well. A tag CI run that
   starts before the release exists still selects the previous release. The
   installer proof is a run that starts after the release is visible.
7. Run `scripts/install.sh` and `scripts/install.ps1` against the new release on
   each native platform, without a pin and with `--version`/`-Version`, then
   `--uninstall`/`-Uninstall`. The installers select the highest semantic
   version among non-draft releases. The GitHub list order is not that version
   order. They reach a prerelease only after it is published.

The Go packaging command refuses a dirty checkout and existing output, validates
each executable's embedded target and clean VCS revision, and rechecks the source
checkout before finalizing manifests. Choose an ignored or external output. It builds
cgo-free amd64/arm64 executables for all three OSes using the pinned toolchain.
Archives contain only the executable, Apache license, upstream third-party license
notices, and short usage guide. Notices are selected from the executable's embedded
module list and pinned module cache, with missing licenses and replacements rejected.
Packaging uses fixed timestamps and is reproducible for identical binary inputs;
this is not a claim of independently reproduced compiler output. Build failures
leave output for diagnosis and never publish automatically.

Native CI runs every shipped architecture: Linux, macOS and Windows on amd64
and arm64 ([decision 0099](decisions/0099-native-ci-for-every-shipped-architecture.md));
Windows arm64 has no race detector. Cross-building alone does not prove
execution on a target. Checksum files detect accidental changes relative
to the release assets; they are not an independent signature or publisher identity.
The release workflow's attestation is that record for archives it built.
Archives published before the workflow have no attestation. The installers
and default `nemalo update` still check only `SHA256SUMS`. Callers with an
independently provisioned trust bundle can opt into offline FIPS 204 ML-DSA
owner-signature verification via `nemalo update --trust-bundle FILE`
([decision 0144](decisions/0144-post-quantum-release-verification-profile.md));
no production keys live in the repository and workflows do not sign releases
automatically.
Downloaded content, validation libraries, personal metadata, and scanner logs must
never enter release assets or Git.

After its existing executable smoke, each native CI job also runs
the following check against the clean cgo-free executable and commit.
Use `bin/nemalo.exe` on Windows.

```sh
go run ./cmd/nativecheck --binary bin/nemalo --commit "$(git rev-parse HEAD)" --terminal --cross-edition --rpc --pdf-streams
```

The harness exercises 39 CLI lifecycle
cases in a new outside-checkout workspace: previews and changed-plan refusals,
import/source preservation, content and evidence, explicit bookmarks, export,
ZIP ingest, integrity, cleanup, conflicting raw restore and fresh purge. It
then runs 173 current-screen observations in real PTY or ConPTY sessions
([decision 0092](decisions/0092-native-terminal-acceptance.md),
[0094](decisions/0094-terminal-keyboard-and-cursor-access.md)), 21 CLI + 16
stdio MCP cross-edition citation replay cases over an original repeated-headings
EPUB and a nearby translated edition, 65 PDF stream checks across both views against the
[exact synthetic cases](../internal/nativecheck/testdata/pdf/README.md), and live `nemalo-rpc/1` stdio bridge
verification ([decision 0124](decisions/0124-local-stdio-rpc-bridge.md)).
Separate `desktop-windows`, `desktop-macos`, and `desktop-linux` CI jobs test
each native desktop shell's core library, live `nemalo rpc` stdio round-trips,
and native release builds
([decision 0125](decisions/0125-native-desktop-shells-over-stdio-rpc.md)).
These cases disable external tool discovery and keep unscanned holdings in
review.
Installed ClamAV or Defender, 7-Zip and FFmpeg are exercised only by the
dispatched `installed-tools.yml` workflow
([decision 0093](decisions/0093-native-installed-tool-acceptance.md)); dispatch
it at the release commit. No report is a real host/plugin test or a release.
Ordinary tests use inert input with a simulated scanner and check the
standard antivirus fixture's digest in memory. Only the explicit installed
tools run writes that fixture and requires the selected scanner to report
findings while retaining the original bytes.
Existing recovery, race, coverage, native Windows boundaries and live-release
installer checks stay.
