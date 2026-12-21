package mcpserver

// Provider capabilities are generated from this table and the server's
// options, so the report and acquisition_start cannot disagree. A state
// describes this server. It is not authorization to download or import.

const providerCapabilityNote = "enabled means this server will run the operation. implemented means Nemalo has it and this server's permissions leave it off. unavailable means this server does not offer it. Gutenberg, arXiv, and PMC stay on the CLI and TUI. OAPEN has no search. A state is not permission to download, import, or treat a file as safe."

// ProviderCapabilities is schema_version 1. Fields are only added.
type ProviderCapabilities struct {
	SchemaVersion int                 `json:"schema_version"`
	Note          string              `json:"note"`
	Operations    []ProviderOperation `json:"operations"`
}

// ProviderOperation is one provider action this server can describe.
type ProviderOperation struct {
	Provider  string `json:"provider"`
	Operation string `json:"operation"`
	Selection string `json:"selection,omitempty"`
	State     string `json:"state"`
	Reason    string `json:"reason,omitempty"`
}

type providerOp struct {
	provider  string
	operation string
	selection string
	network   bool
	write     bool
	jobs      bool
	mcp       bool
	absent    string
}

// mcpProviderOps is the source for both the capability report and the
// acquisition gate. Order is the report order.
var mcpProviderOps = []providerOp{
	{provider: "openlibrary", operation: "search", network: true, mcp: true},
	{provider: "archive", operation: "search", network: true, mcp: true},
	{provider: "openalex", operation: "search", network: true, mcp: true},
	{provider: "librivox", operation: "search", network: true, mcp: true},
	{provider: "europepmc", operation: "search", network: true, mcp: true},
	{provider: "archive", operation: "evaluate", network: true, mcp: true},
	{provider: "openalex", operation: "evaluate", network: true, mcp: true},
	{provider: "doi", operation: "evaluate", network: true, mcp: true},
	{provider: "oapen", operation: "evaluate", network: true, mcp: true},
	{provider: "archive", operation: "acquire", selection: "file", network: true, write: true, jobs: true, mcp: true},
	{provider: "archive", operation: "acquire", selection: "recording", network: true, write: true, jobs: true, mcp: true},
	{provider: "oapen", operation: "acquire", selection: "file", network: true, write: true, jobs: true, mcp: true},
	{provider: "gutenberg", operation: "evaluate", absent: "not_in_mcp"},
	{provider: "gutenberg", operation: "acquire", selection: "file", absent: "not_in_mcp"},
	{provider: "arxiv", operation: "evaluate", absent: "not_in_mcp"},
	{provider: "arxiv", operation: "acquire", selection: "file", absent: "not_in_mcp"},
	{provider: "pmc", operation: "evaluate", absent: "not_in_mcp"},
	{provider: "pmc", operation: "acquire", selection: "file", absent: "not_in_mcp"},
	{provider: "oapen", operation: "search", absent: "no_search"},
}

func (op providerOp) classify(opts Options) (string, string) {
	if !op.mcp {
		return "unavailable", op.absent
	}
	if op.network && !opts.Network {
		return "implemented", "network_off"
	}
	if op.write && !opts.Write {
		return "implemented", "write_off"
	}
	if op.jobs && opts.Jobs == nil {
		return "implemented", "jobs_off"
	}
	return "enabled", ""
}

func providerCapabilities(opts Options) ProviderCapabilities {
	ops := make([]ProviderOperation, 0, len(mcpProviderOps))
	for _, op := range mcpProviderOps {
		state, reason := op.classify(opts)
		ops = append(ops, ProviderOperation{Provider: op.provider, Operation: op.operation, Selection: op.selection, State: state, Reason: reason})
	}
	return ProviderCapabilities{SchemaVersion: 1, Note: providerCapabilityNote, Operations: ops}
}

// providerEnabled reports whether this server will run that operation.
func providerEnabled(opts Options, provider, operation, selection string) bool {
	for _, op := range mcpProviderOps {
		if op.provider == provider && op.operation == operation && op.selection == selection {
			state, _ := op.classify(opts)
			return state == "enabled"
		}
	}
	return false
}
