package nativecheck

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"reflect"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/blisspixel/nemalo/internal/content"
	"github.com/blisspixel/nemalo/internal/library"
)

type CrossEditionReport struct {
	Schema            string    `json:"schema"`
	Status            string    `json:"status"`
	OriginalAssetID   string    `json:"original_asset_id,omitempty"`
	TranslatedAssetID string    `json:"translated_asset_id,omitempty"`
	OriginalSHA256    string    `json:"original_sha256,omitempty"`
	TranslatedSHA256  string    `json:"translated_sha256,omitempty"`
	CLICommands       []Command `json:"cli_commands"`
	MCPCalls          []MCPCall `json:"mcp_calls"`
}

type MCPCall struct {
	Name          string        `json:"name"`
	Tool          string        `json:"tool"`
	ExpectedError bool          `json:"expected_error"`
	IsError       bool          `json:"is_error"`
	Status        string        `json:"status,omitempty"`
	Duration      time.Duration `json:"duration_ns"`
}

type mcpOpener func(ctx context.Context, in invocation) (*mcp.ClientSession, error)

func openStdioMCP(ctx context.Context, in invocation) (*mcp.ClientSession, error) {
	cmd := exec.CommandContext(ctx, in.binary, in.args...)
	cmd.Dir, cmd.Env = in.directory, in.env
	cmd.WaitDelay = time.Second
	client := mcp.NewClient(&mcp.Implementation{Name: "nemalo-nativecheck", Version: "1"}, nil)
	return client.Connect(ctx, &mcp.CommandTransport{Command: cmd, TerminateDuration: 3 * time.Second}, nil)
}

func repeatedHeadingsBookFixture(title, lang, isbn, firstBody, secondBody string) ([]byte, error) {
	return zipFixture([][2]string{
		{"mimetype", "application/epub+zip"},
		{"META-INF/container.xml", `<container xmlns="urn:oasis:names:tc:opendocument:xmlns:container"><rootfiles><rootfile full-path="book.opf" media-type="application/oebps-package+xml"/></rootfiles></container>`},
		{"book.opf", `<package xmlns="http://www.idpf.org/2007/opf" version="3.0"><metadata xmlns:dc="http://purl.org/dc/elements/1.1/"><dc:title>` + title + `</dc:title><dc:language>` + lang + `</dc:language><dc:identifier>urn:isbn:` + isbn + `</dc:identifier></metadata><manifest><item id="ch1" href="ch1.xhtml" media-type="application/xhtml+xml"/><item id="ch2" href="ch2.xhtml" media-type="application/xhtml+xml"/><item id="nav" href="nav.xhtml" media-type="application/xhtml+xml" properties="nav"/></manifest><spine><itemref idref="ch1"/><itemref idref="ch2"/></spine></package>`},
		{"ch1.xhtml", `<html xmlns="http://www.w3.org/1999/xhtml" xmlns:epub="http://www.idpf.org/2007/ops"><body><h1 id="h1">Chapter I</h1><p><span epub:type="pagebreak" id="p1"/>` + firstBody + `</p></body></html>`},
		{"ch2.xhtml", `<html xmlns="http://www.w3.org/1999/xhtml" xmlns:epub="http://www.idpf.org/2007/ops"><body><h1 id="h2">Chapter I</h1><p><span epub:type="pagebreak" id="p2"/>` + secondBody + `</p></body></html>`},
		{"nav.xhtml", `<html xmlns="http://www.w3.org/1999/xhtml" xmlns:epub="http://www.idpf.org/2007/ops"><body><nav epub:type="toc"><ol><li><a href="ch1.xhtml#h1">Chapter I</a></li><li><a href="ch2.xhtml#h2">Chapter I</a></li></ol></nav><nav epub:type="page-list"><ol><li><a href="ch1.xhtml#p1">1</a></li><li><a href="ch2.xhtml#p2">2</a></li></ol></nav></body></html>`},
	})
}

func (s *suite) mcpCall(report *CrossEditionReport, session *mcp.ClientSession, name, tool string, wantErr bool, dst any, args map[string]any) {
	if !s.guard() {
		return
	}
	started := time.Now()
	callCtx, cancel := context.WithTimeout(s.ctx, commandDeadline)
	defer cancel()
	res, err := session.CallTool(callCtx, &mcp.CallToolParams{Name: tool, Arguments: args})
	dur := time.Since(started)
	if err != nil {
		report.MCPCalls = append(report.MCPCalls, MCPCall{Name: name, Tool: tool, ExpectedError: wantErr, IsError: true, Duration: dur})
		s.fail(fmt.Errorf("%s (%s): %w", name, tool, err))
		return
	}
	raw, err := json.Marshal(res.StructuredContent)
	if err != nil {
		report.MCPCalls = append(report.MCPCalls, MCPCall{Name: name, Tool: tool, ExpectedError: wantErr, IsError: res.IsError, Duration: dur})
		s.fail(fmt.Errorf("%s (%s): invalid structured content: %w", name, tool, err))
		return
	}
	var env struct {
		SchemaVersion int             `json:"schema_version"`
		Tool          string          `json:"tool"`
		Data          json.RawMessage `json:"data"`
		Error         string          `json:"error"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		report.MCPCalls = append(report.MCPCalls, MCPCall{Name: name, Tool: tool, ExpectedError: wantErr, IsError: res.IsError, Duration: dur})
		s.fail(fmt.Errorf("%s (%s): invalid MCP envelope: %w", name, tool, err))
		return
	}
	var statusHolder struct {
		Status string `json:"status"`
	}
	_ = json.Unmarshal(env.Data, &statusHolder)
	report.MCPCalls = append(report.MCPCalls, MCPCall{Name: name, Tool: tool, ExpectedError: wantErr, IsError: res.IsError, Status: statusHolder.Status, Duration: dur})
	// Hosts may consume only the text block. Check refusals as well as
	// successful reads so neither representation leaks extra content.
	if len(res.Content) != 1 {
		s.fail(fmt.Errorf("%s: expected one MCP text block", name))
		return
	}
	block, ok := res.Content[0].(*mcp.TextContent)
	var text, structured any
	if !ok || block == nil || json.Unmarshal([]byte(block.Text), &text) != nil ||
		json.Unmarshal(raw, &structured) != nil || !reflect.DeepEqual(text, structured) {
		s.fail(fmt.Errorf("%s: MCP text and structured results disagree", name))
		return
	}
	if env.SchemaVersion != 1 || env.Tool != tool {
		s.fail(fmt.Errorf("%s (%s): unexpected MCP envelope schema=%d tool=%q", name, tool, env.SchemaVersion, env.Tool))
		return
	}
	if res.IsError != wantErr {
		s.fail(fmt.Errorf("%s (%s): is_error=%v, want %v (error=%q)", name, tool, res.IsError, wantErr, env.Error))
		return
	}
	if (!wantErr && env.Error != "") || (wantErr && env.Error == "") {
		s.fail(fmt.Errorf("%s (%s): inconsistent MCP error field %q", name, tool, env.Error))
		return
	}
	if dst != nil {
		if err := json.Unmarshal(env.Data, dst); err != nil {
			s.fail(fmt.Errorf("%s (%s): decode data: %w", name, tool, err))
		}
	}
}

func (s *suite) requireNoEvidenceLeak(name string, got content.Result) {
	s.require(got.Status == "stale_reference" && got.Text == "" && got.Locator == nil && got.Evidence == nil &&
		got.Resource == nil && got.Continuation == "" && len(got.Units) == 0 && len(got.Navigation) == 0 &&
		len(got.Ranges) == 0 && len(got.Parts) == 0, name+": refused evidence read leaked payload or wrong status")
}

// crossEdition exercises the issue 63 cross-edition citation replay contract
// over both clean CLI commands and a clean read-only stdio MCP server using
// the selected native executable.
func (s *suite) crossEdition() {
	r := &CrossEditionReport{Schema: "nemalo-cross-edition-check/1", Status: "failed", CLICommands: []Command{}, MCPCalls: []MCPCall{}}
	s.result.CrossEdition = r
	s.mkdir("edition-library")
	s.mkdir("edition-source")
	origBytes, err := repeatedHeadingsBookFixture(
		"Repeated Headings Treatise",
		"en",
		"9780000000001",
		"Original first section argument with enough prose to establish the edition.",
		"Original second section sharing the repeated heading. Later qualification with bounded continuation text.",
	)
	s.fail(err)
	transBytes, err := repeatedHeadingsBookFixture(
		"Repeated Headings Treatise",
		"fr",
		"9780000000002",
		"Traduction revue de la premiere section avec assez de prose pour etablir cette edition.",
		"Deuxieme section traduite portant le meme titre repete. Nuance ulterieure avec continuation bornee.",
	)
	s.fail(err)
	if !s.guard() {
		return
	}
	origSum, transSum := sha256.Sum256(origBytes), sha256.Sum256(transBytes)
	r.OriginalSHA256 = hex.EncodeToString(origSum[:])
	r.TranslatedSHA256 = hex.EncodeToString(transSum[:])
	s.write("edition-source/original.epub", origBytes)
	s.write("edition-source/original-copy.epub", origBytes)
	s.write("edition-source/translated.epub", transBytes)
	if !s.guard() {
		return
	}

	lib := s.path("edition-library")
	var origHeld, transHeld library.ImportResult
	s.callInto(&r.CLICommands, "edition-init", 0, nil, "library", "init", lib)
	s.callInto(&r.CLICommands, "edition-import-original", 0, &origHeld, "library", "import", lib, s.path("edition-source/original.epub"), "--apply")
	s.callInto(&r.CLICommands, "edition-import-translated", 0, &transHeld, "library", "import", lib, s.path("edition-source/translated.epub"), "--apply")
	s.require(origHeld.Applied && transHeld.Applied && origHeld.AssetID != "" && transHeld.AssetID != "" && origHeld.AssetID != transHeld.AssetID, "distinct editions did not import with distinct asset IDs")
	if !s.guard() {
		return
	}
	r.OriginalAssetID = origHeld.AssetID
	r.TranslatedAssetID = transHeld.AssetID

	beforeReads := s.snapshot("edition-library")

	// 1. Clean CLI checks: repeated headings navigation, exact replay, wrong-edition refusals, fresh identity.
	var navResult content.Result
	s.callInto(&r.CLICommands, "edition-cli-orig-nav", 0, &navResult, "content", "navigation", lib, "--root", lib, "--asset", origHeld.AssetID)
	s.require(len(navResult.Navigation) == 1 && len(navResult.Navigation[0].Entries) == 2 && navResult.Navigation[0].Entries[0].Label == "Chapter I" && navResult.Navigation[0].Entries[1].Label == "Chapter I", "repeated headings fixture did not expose two identical chapter headings")

	origTextArgs := []string{"content", "read", lib, "--root", lib, "--asset", origHeld.AssetID, "--representation", "epub-text/2", "--unit", "1", "--max-bytes", "48"}
	transTextArgs := []string{"content", "read", lib, "--root", lib, "--asset", transHeld.AssetID, "--representation", "epub-text/2", "--unit", "1", "--max-bytes", "48"}
	var origText, origReplay, wrongEdText, wrongEdCursor, transText, transReplay content.Result
	s.callInto(&r.CLICommands, "edition-cli-orig-text-evidence", 0, &origText, append(append([]string{}, origTextArgs...), "--evidence")...)
	if !s.guard() {
		return
	}
	s.require(origText.Evidence != nil && origText.Locator != nil && origText.Continuation != "" && strings.Contains(origText.Text, "Original second"), "CLI original evidence missing quotation, locator, or continuation")
	if !s.guard() {
		return
	}
	origRef := origText.Evidence.Reference
	s.callInto(&r.CLICommands, "edition-cli-orig-text-replay", 0, &origReplay, append(append([]string{}, origTextArgs...), "--evidence-reference", origRef)...)
	a, _ := json.Marshal(origText)
	b, _ := json.Marshal(origReplay)
	s.require(bytes.Equal(a, b), "CLI exact replay diverged from original evidence")

	s.callInto(&r.CLICommands, "edition-cli-wrong-edition-text-refused", 1, &wrongEdText, append(append([]string{}, transTextArgs...), "--evidence-reference", origRef)...)
	s.requireNoEvidenceLeak("edition-cli-wrong-edition-text-refused", wrongEdText)

	s.callInto(&r.CLICommands, "edition-cli-wrong-edition-cursor-refused", 1, &wrongEdCursor, "content", "read", lib, "--root", lib, "--asset", transHeld.AssetID, "--representation", "epub-text/2", "--cursor", origText.Continuation, "--max-bytes", "48", "--evidence")
	s.requireNoEvidenceLeak("edition-cli-wrong-edition-cursor-refused", wrongEdCursor)

	origNavArgs := []string{"content", "read", lib, "--root", lib, "--asset", origHeld.AssetID, "--representation", "epub-nav/1", "--unit", "1", "--max-bytes", "48"}
	transNavArgs := []string{"content", "read", lib, "--root", lib, "--asset", transHeld.AssetID, "--representation", "epub-nav/1", "--unit", "1", "--max-bytes", "48"}
	var origNav, origNavReplay, wrongEdNav content.Result
	s.callInto(&r.CLICommands, "edition-cli-orig-nav-evidence", 0, &origNav, append(append([]string{}, origNavArgs...), "--evidence")...)
	if !s.guard() {
		return
	}
	s.require(origNav.Evidence != nil && origNav.Continuation != "" && strings.Contains(origNav.Text, "Original second"), "CLI epub-nav/1 original evidence missing fields")
	if !s.guard() {
		return
	}
	origNavRef := origNav.Evidence.Reference
	s.callInto(&r.CLICommands, "edition-cli-orig-nav-replay", 0, &origNavReplay, append(append([]string{}, origNavArgs...), "--evidence-reference", origNavRef)...)
	na, _ := json.Marshal(origNav)
	nb, _ := json.Marshal(origNavReplay)
	s.require(bytes.Equal(na, nb), "CLI epub-nav/1 exact replay diverged")

	s.callInto(&r.CLICommands, "edition-cli-wrong-edition-nav-refused", 1, &wrongEdNav, append(append([]string{}, transNavArgs...), "--evidence-reference", origNavRef)...)
	s.requireNoEvidenceLeak("edition-cli-wrong-edition-nav-refused", wrongEdNav)

	var transCite struct {
		MetadataSHA256 string `json:"metadata_sha256"`
	}
	s.callInto(&r.CLICommands, "edition-cli-trans-citation", 0, &transCite, "library", "citation", lib, "--asset", transHeld.AssetID)
	s.callInto(&r.CLICommands, "edition-cli-trans-fresh-evidence", 0, &transText, append(append([]string{}, transTextArgs...), "--evidence")...)
	if !s.guard() {
		return
	}
	s.require(transText.Evidence != nil && strings.Contains(transText.Text, "Deuxieme section") && transText.AssetID != origText.AssetID && transText.RepresentationID != origText.RepresentationID && transText.Evidence.Metadata.HoldingSHA256 != origText.Evidence.Metadata.HoldingSHA256 && transText.Evidence.MetadataSHA256 == transCite.MetadataSHA256 && transText.Evidence.Reference != origRef, "CLI fresh translated citation did not receive a new immutable identity")
	if !s.guard() {
		return
	}
	s.callInto(&r.CLICommands, "edition-cli-trans-fresh-replay", 0, &transReplay, append(append([]string{}, transTextArgs...), "--evidence-reference", transText.Evidence.Reference)...)
	ta, _ := json.Marshal(transText)
	tb, _ := json.Marshal(transReplay)
	s.require(bytes.Equal(ta, tb), "CLI fresh translated replay diverged")

	// 2. Clean stdio MCP client checks over the same real executable.
	openMCP := func() *mcp.ClientSession {
		if !s.guard() {
			return nil
		}
		in, err := s.checkedInvocation([]string{"mcp", "serve", "--transport", "stdio", "--scope", lib, "--no-network"})
		if err != nil {
			s.fail(err)
			return nil
		}
		opener := s.openMCP
		if opener == nil {
			opener = openStdioMCP
		}
		session, err := opener(s.ctx, in)
		if err != nil {
			s.fail(fmt.Errorf("open stdio MCP: %w", err))
			return nil
		}
		return session
	}
	closeMCP := func(session *mcp.ClientSession) {
		if session != nil {
			_ = session.Close()
		}
	}

	var compactRef string
	session := openMCP()
	if session != nil {
		var mcpOrig, mcpReplay, mcpWrongEd, mcpWrongCur, mcpWrongNav, mcpTrans, mcpTransReplay content.Result
		s.mcpCall(r, session, "edition-mcp-orig-text-evidence", "content_read", false, &mcpOrig, map[string]any{"catalog": lib, "root": lib, "asset": origHeld.AssetID, "representation": "epub-text/2", "unit": 1, "max_bytes": 48, "evidence": true})
		s.require(mcpOrig.Evidence != nil && mcpOrig.Evidence.Reference == origRef && mcpOrig.Text == origText.Text, "MCP original evidence diverged from CLI")

		s.mcpCall(r, session, "edition-mcp-orig-text-replay", "content_read", false, &mcpReplay, map[string]any{"catalog": lib, "root": lib, "asset": origHeld.AssetID, "representation": "epub-text/2", "unit": 1, "max_bytes": 48, "evidence_reference": origRef})
		s.require(mcpReplay.Evidence != nil && mcpReplay.Evidence.Reference == origRef && mcpReplay.Text == origText.Text, "MCP exact replay diverged")

		s.mcpCall(r, session, "edition-mcp-wrong-edition-text-refused", "content_read", true, &mcpWrongEd, map[string]any{"catalog": lib, "root": lib, "asset": transHeld.AssetID, "representation": "epub-text/2", "unit": 1, "max_bytes": 48, "evidence_reference": origRef})
		s.requireNoEvidenceLeak("edition-mcp-wrong-edition-text-refused", mcpWrongEd)

		s.mcpCall(r, session, "edition-mcp-wrong-edition-cursor-refused", "content_read", true, &mcpWrongCur, map[string]any{"catalog": lib, "root": lib, "asset": transHeld.AssetID, "representation": "epub-text/2", "cursor": origText.Continuation, "max_bytes": 48, "evidence": true})
		s.requireNoEvidenceLeak("edition-mcp-wrong-edition-cursor-refused", mcpWrongCur)

		s.mcpCall(r, session, "edition-mcp-wrong-edition-nav-refused", "content_read", true, &mcpWrongNav, map[string]any{"catalog": lib, "root": lib, "asset": transHeld.AssetID, "representation": "epub-nav/1", "unit": 1, "max_bytes": 48, "evidence_reference": origNavRef})
		s.requireNoEvidenceLeak("edition-mcp-wrong-edition-nav-refused", mcpWrongNav)

		var mcpCite struct {
			MetadataSHA256 string `json:"metadata_sha256"`
		}
		s.mcpCall(r, session, "edition-mcp-trans-citation", "library_citation", false, &mcpCite, map[string]any{"library": lib, "asset": transHeld.AssetID})
		s.require(mcpCite.MetadataSHA256 == transCite.MetadataSHA256, "MCP citation metadata diverged from CLI")

		s.mcpCall(r, session, "edition-mcp-trans-fresh-evidence", "content_read", false, &mcpTrans, map[string]any{"catalog": lib, "root": lib, "asset": transHeld.AssetID, "representation": "epub-text/2", "unit": 1, "max_bytes": 48, "evidence": true})
		s.require(mcpTrans.Evidence != nil && mcpTrans.Evidence.Reference == transText.Evidence.Reference && mcpTrans.Evidence.Reference != origRef, "MCP fresh translated citation diverged from CLI or reused original identity")

		s.mcpCall(r, session, "edition-mcp-trans-fresh-replay", "content_read", false, &mcpTransReplay, map[string]any{"catalog": lib, "root": lib, "asset": transHeld.AssetID, "representation": "epub-text/2", "unit": 1, "max_bytes": 48, "evidence_reference": transText.Evidence.Reference})
		s.require(mcpTransReplay.Evidence != nil && mcpTransReplay.Evidence.Reference == transText.Evidence.Reference, "MCP fresh translated replay failed")

		compactRef = s.compactContinuation(r, session, lib, origText.Continuation)
		s.editionBatch(r, session, lib, origRef, compactRef, transText.Evidence.Reference, false)
		closeMCP(session)
	}
	s.unchanged("edition-library", beforeReads)

	// 3. Changed holding/metadata on the original edition invalidates old references in both CLI and a fresh MCP session.
	var linked library.ImportResult
	s.callInto(&r.CLICommands, "edition-import-original-second-source", 0, &linked, "library", "import", lib, s.path("edition-source/original-copy.epub"), "--apply")
	s.require(linked.Applied && !linked.AlreadyHeld && linked.AssetID == origHeld.AssetID, "second provenance import did not update holding metadata")
	if !s.guard() {
		return
	}
	afterMeta := s.snapshot("edition-library")

	var cliStaleMeta, cliFreshMeta content.Result
	s.callInto(&r.CLICommands, "edition-cli-changed-metadata-refused", 1, &cliStaleMeta, append(append([]string{}, origTextArgs...), "--evidence-reference", origRef)...)
	s.requireNoEvidenceLeak("edition-cli-changed-metadata-refused", cliStaleMeta)

	session2 := openMCP()
	if session2 != nil {
		var mcpStaleMeta content.Result
		s.mcpCall(r, session2, "edition-mcp-changed-metadata-refused", "content_read", true, &mcpStaleMeta, map[string]any{"catalog": lib, "root": lib, "asset": origHeld.AssetID, "representation": "epub-text/2", "unit": 1, "max_bytes": 48, "evidence_reference": origRef})
		s.requireNoEvidenceLeak("edition-mcp-changed-metadata-refused", mcpStaleMeta)
		s.editionBatch(r, session2, lib, origRef, compactRef, transText.Evidence.Reference, true)
		closeMCP(session2)
	}

	s.callInto(&r.CLICommands, "edition-cli-orig-fresh-after-metadata", 0, &cliFreshMeta, append(append([]string{}, origTextArgs...), "--evidence")...)
	if !s.guard() {
		return
	}
	s.require(cliFreshMeta.Evidence != nil && cliFreshMeta.AssetID == origHeld.AssetID && cliFreshMeta.Evidence.Reference != origRef && cliFreshMeta.Evidence.MetadataSHA256 != origText.Evidence.MetadataSHA256 && cliFreshMeta.Evidence.Metadata.HoldingSHA256 != origText.Evidence.Metadata.HoldingSHA256, "fresh citation after metadata change did not receive a new immutable identity")
	s.unchanged("edition-library", afterMeta)

	if s.guard() {
		if len(r.CLICommands) != 21 || len(r.MCPCalls) != 16 {
			s.fail(errors.New("cross-edition check recorded an incomplete CLI or MCP sequence"))
			return
		}
		r.Status = "passed"
	}
}
