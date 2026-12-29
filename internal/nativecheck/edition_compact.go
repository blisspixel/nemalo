package nativecheck

import (
	"reflect"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/blisspixel/nemalo/internal/app"
	"github.com/blisspixel/nemalo/internal/content"
)

// Continue the CLI passage through stdio. Each call starts from the same
// cursor so a client that drops the manifest can be compared to the default.
func (s *suite) compactContinuation(r *CrossEditionReport, session *mcp.ClientSession, lib, cursor string) string {
	read := func(name string, options map[string]any) content.Result {
		options["catalog"], options["root"], options["asset"], options["cursor"] = lib, lib, r.OriginalAssetID, cursor
		var got content.Result
		s.mcpCall(r, session, "edition-mcp-continuation-"+name, "content_read", false, &got, options)
		return got
	}
	all := read("default", map[string]any{})
	selected := read("selected", map[string]any{"units": "selected"})
	none := read("none", map[string]any{"units": "none"})
	alias := read("alias", map[string]any{"include_units": false})
	s.require(len(all.Units) == 2 && len(selected.Units) == 1 && reflect.DeepEqual(selected.Units[0], all.Units[1]) && len(none.Units) == 0 && len(alias.Units) == 0, "continuation manifest did not match requested mode")
	all.Units, selected.Units = nil, nil
	s.require(all.Text != "" && all.Locator != nil && reflect.DeepEqual(all, selected) && reflect.DeepEqual(all, none) && reflect.DeepEqual(all, alias), "compact continuation changed the passage or locator")

	bound := read("evidence", map[string]any{"units": "none", "evidence": true})
	s.require(bound.Evidence != nil && bound.Text == all.Text && reflect.DeepEqual(bound.Locator, all.Locator) && len(bound.Units) == 0, "compact evidence lost its selected passage")
	if !s.guard() {
		return ""
	}
	ref := bound.Evidence.Reference
	sel := bound.Evidence.Selection
	s.require(strings.HasPrefix(ref, "nemaloevidence3:") && sel.UnitsMode == "none" && sel.Cursor == cursor && sel.MaxBytes == 48, "compact evidence omitted effective cursor options")
	var replay, refused content.Result
	args := []string{"content", "read", lib, "--root", lib, "--asset", r.OriginalAssetID, "--cursor", cursor, "--max-bytes", "48", "--evidence-reference", ref, "--units"}
	s.callInto(&r.CLICommands, "edition-cli-compact-replay", 0, &replay, append(args, "none")...)
	s.require(reflect.DeepEqual(replay, bound), "CLI replay of MCP compact evidence diverged")
	s.callInto(&r.CLICommands, "edition-cli-compact-mismatch", 1, &refused, append(args, "selected")...)
	s.requireNoEvidenceLeak("changed compact manifest", refused)
	return ref
}

// A provenance update invalidates both versions for the original holding.
// The translation and malformed sentinel must retain their own statuses.
func (s *suite) editionBatch(r *CrossEditionReport, session *mcp.ClientSession, lib, original, compact, translation string, changed bool) {
	refs := []string{original, compact, "nemaloevidence3:bad", translation}
	phase, status, binding := "before", "current", ""
	if changed {
		phase, status, binding = "after", "stale", "holding"
	}
	args := []string{"library", "evidence-check", lib}
	for _, ref := range refs {
		args = append(args, "--ref", ref)
	}
	var cli, remote app.EvidenceCheckResult
	s.callInto(&r.CLICommands, "edition-cli-batch-"+phase, 0, &cli, args...)
	s.mcpCall(r, session, "edition-mcp-batch-"+phase, "evidence_check", false, &remote, map[string]any{"library": lib, "references": refs})
	want := []app.EvidenceCheckItem{
		{Reference: original, AssetID: r.OriginalAssetID, Status: status, StaleBinding: binding},
		{Reference: compact, AssetID: r.OriginalAssetID, Status: status, StaleBinding: binding},
		{Reference: refs[2], Status: "invalid_reference"},
		{Reference: translation, AssetID: r.TranslatedAssetID, Status: "current"},
	}
	s.require(cli.ByteStatus == "not_revalidated" && reflect.DeepEqual(cli.Items, want) && reflect.DeepEqual(cli, remote), "CLI and MCP batch evidence statuses incorrect "+phase+" provenance change")
}
