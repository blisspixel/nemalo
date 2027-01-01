// Package rpc implements Nemalo's local newline-delimited JSON-RPC 2.0 stdio
// bridge over shared internal/app services for native desktop shells.
//
// It opens no network sockets, requires no CGO, enforces explicit network
// policy, routes every library/content/reader operation through internal/app
// and internal/reader without duplicating policy, and exits cleanly on stdin
// EOF.
package rpc

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"time"

	"github.com/blisspixel/nemalo/internal/app"
	"github.com/blisspixel/nemalo/internal/buildinfo"
	"github.com/blisspixel/nemalo/internal/config"
	"github.com/blisspixel/nemalo/internal/content"
	"github.com/blisspixel/nemalo/internal/library"
	"github.com/blisspixel/nemalo/internal/present"
	"github.com/blisspixel/nemalo/internal/textsafe"
)

const (
	// Protocol identifies the stdio bridge protocol contract.
	Protocol = "nemalo-rpc/1"
	// ProtocolVersion is the integer version of the stdio bridge contract.
	ProtocolVersion = 1
	// MaxRequestBytes caps a single newline-delimited JSON-RPC request frame.
	MaxRequestBytes = 2 << 20
)

// Standard and application JSON-RPC 2.0 error codes.
const (
	CodeParseError      = -32700
	CodeInvalidRequest  = -32600
	CodeMethodNotFound  = -32601
	CodeInvalidParams   = -32602
	CodeInternalError   = -32603
	CodeOperationFailed = -32001
	CodeNetworkDisabled = -32003
	CodeJournalFull     = -32004
)

// Options configures a stdio JSON-RPC bridge server.
type Options struct {
	Service        app.Service
	Paths          config.Paths
	Config         config.Config
	ConfigFault    string
	Version        string
	NetworkEnabled bool
	Lookup         func(string) (string, error)
}

// Server serves newline-delimited JSON-RPC 2.0 requests over a local pipe.
type Server struct {
	opts     Options
	handlers map[string]handlerFunc
}

type handlerFunc func(ctx context.Context, params json.RawMessage) (any, *Error)

type request struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type response struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *Error          `json:"error,omitempty"`
}

// Error is a JSON-RPC 2.0 error object.
type Error struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (e *Error) Error() string {
	if e == nil {
		return ""
	}
	return fmt.Sprintf("rpc error %d: %s", e.Code, e.Message)
}

// New constructs a Server bound to opts.Service.
func New(opts Options) *Server {
	if opts.Lookup == nil {
		opts.Lookup = app.Lookup
	}
	if opts.Service.DerivationCache == nil {
		opts.Service.DerivationCache = content.NewDerivationCache(content.DefaultDerivationCacheBytes)
	}
	s := &Server{opts: opts}
	s.handlers = map[string]handlerFunc{
		"system.hello":            s.handleHello,
		"theme.spec":              s.handleThemeSpec,
		"doctor.report":           s.handleDoctor,
		"library.status":          s.handleLibraryStatus,
		"library.init":            s.handleLibraryInit,
		"library.holdings":        s.handleLibraryHoldings,
		"library.related":         s.handleLibraryRelated,
		"library.recordings":      s.handleLibraryRecordings,
		"library.citation":        s.handleLibraryCitation,
		"library.citation_export": s.handleLibraryCitationExport,
		"library.check":           s.handleLibraryCheck,
		"library.compact":         s.handleLibraryCompact,
		"evidence.check":          s.handleEvidenceCheck,
		"library.import":          s.handleLibraryImport,
		"library.ingest":          s.handleLibraryIngest,
		"library.rescan":          s.handleLibraryRescan,
		"library.open":            s.handleLibraryOpen,
		"library.export":          s.handleLibraryExport,
		"library.cleanup":         s.handleLibraryCleanup,
		"library.restore":         s.handleLibraryRestore,
		"library.purge":           s.handleLibraryPurge,
		"discovery.search":        s.handleDiscoverySearch,
		"discovery.evaluate":      s.handleDiscoveryEvaluate,
		"acquisition.start":       s.handleAcquisitionStart,
		"jobs.snapshot":           s.handleJobsSnapshot,
		"collections.status":      s.handleCollectionsStatus,
		"collections.diff":        s.handleCollectionsDiff,
		"content.units":           s.handleContentUnits,
		"content.navigation":      s.handleContentNavigation,
		"content.pages":           s.handleContentPages,
		"content.read":            s.handleContentRead,
		"content.locate":          s.handleContentLocate,
		"content.search":          s.handleContentSearch,
		"content.cover":           s.handleContentCover,
		"reader.load":             s.handleReaderLoad,
		"bookmarks.list":          s.handleBookmarksList,
		"bookmarks.enable":        s.handleBookmarksEnable,
		"bookmarks.disable":       s.handleBookmarksDisable,
		"bookmarks.bound.bind":    s.boundHandler("bind"),
		"bookmarks.bound.save":    s.boundHandler("save"),
		"bookmarks.bound.note":    s.boundHandler("note"),
		"bookmarks.bound.release": s.boundHandler("release"),
		"bookmarks.save":          s.handleBookmarksSave,
		"bookmarks.note":          s.handleBookmarksNote,
		"bookmarks.delete":        s.handleBookmarksDelete,
		"bookmarks.resume":        s.handleBookmarksResume,
		"reading_list.status":     s.handleReadingListStatus,
		"reading_list.add":        s.handleReadingListAdd,
		"reading_list.open":       s.handleReadingListOpen,
		"reading_list.remove":     s.handleReadingListRemove,
		"notes.import":            s.handleNotesImport,
		"notes.list":              s.handleNotesList,
		"notes.remove":            s.handleNotesRemove,
		"speech.status":           s.handleSpeechStatus,
		"speech.speak":            s.handleSpeechSpeak,
	}
	return s
}

// Methods returns the sorted list of RPC method names supported by s.
func (s *Server) Methods() []string {
	out := make([]string, 0, len(s.handlers))
	for name := range s.handlers {
		out = append(out, name)
	}
	slices.Sort(out)
	return out
}

// Serve reads newline-delimited JSON-RPC 2.0 requests from in and writes
// single-line JSON-RPC 2.0 responses to out until EOF or context cancellation.
func (s *Server) Serve(ctx context.Context, in io.Reader, out io.Writer) error {
	// A Server may serve several independent pipes. Only this loop owns b.
	var b bookmarkSession
	defer b.clear()
	reader := bufio.NewReaderSize(in, 64<<10)
	for {
		if err := ctx.Err(); err != nil {
			return nil
		}
		line, tooLarge, err := readLineLimited(reader, MaxRequestBytes)
		if errors.Is(err, io.EOF) && len(line) == 0 && !tooLarge {
			return nil
		}
		if err != nil && !errors.Is(err, io.EOF) {
			return err
		}
		if tooLarge {
			if werr := writeResponse(out, response{
				JSONRPC: "2.0",
				ID:      json.RawMessage("null"),
				Error:   &Error{Code: CodeInvalidRequest, Message: "request exceeds maximum frame size"},
			}); werr != nil {
				return werr
			}
			if errors.Is(err, io.EOF) {
				return nil
			}
			continue
		}
		trimmed := bytes.TrimSpace(line)
		if len(trimmed) == 0 {
			if errors.Is(err, io.EOF) {
				return nil
			}
			continue
		}
		b.expire(time.Now())
		resp, notify := s.dispatchSession(ctx, trimmed, &b)
		if !notify {
			if werr := writeResponse(out, resp); werr != nil {
				return werr
			}
		}
		if errors.Is(err, io.EOF) {
			return nil
		}
	}
}

func (s *Server) dispatch(ctx context.Context, raw []byte) (response, bool) {
	return s.dispatchSession(ctx, raw, nil)
}

func (s *Server) dispatchSession(ctx context.Context, raw []byte, b *bookmarkSession) (response, bool) {
	if !json.Valid(raw) {
		return response{
			JSONRPC: "2.0",
			ID:      json.RawMessage("null"),
			Error:   &Error{Code: CodeParseError, Message: "invalid JSON request"},
		}, false
	}
	if len(raw) == 0 || raw[0] != '{' {
		return response{
			JSONRPC: "2.0",
			ID:      json.RawMessage("null"),
			Error:   &Error{Code: CodeInvalidRequest, Message: "request must be a JSON object"},
		}, false
	}
	var req request
	if err := json.Unmarshal(raw, &req); err != nil {
		return response{
			JSONRPC: "2.0",
			ID:      json.RawMessage("null"),
			Error:   &Error{Code: CodeInvalidRequest, Message: "invalid JSON-RPC request object"},
		}, false
	}
	trimmedID := bytes.TrimSpace(req.ID)
	notify := len(trimmedID) == 0
	id := req.ID
	if notify {
		id = json.RawMessage("null")
	} else if !validRPCRequestID(trimmedID) {
		return response{
			JSONRPC: "2.0",
			ID:      json.RawMessage("null"),
			Error:   &Error{Code: CodeInvalidRequest, Message: "request id must be a string, number, or null"},
		}, false
	}
	if req.JSONRPC != "2.0" || strings.TrimSpace(req.Method) == "" {
		return response{
			JSONRPC: "2.0",
			ID:      id,
			Error:   &Error{Code: CodeInvalidRequest, Message: "request must specify jsonrpc 2.0 and a method"},
		}, false
	}
	fn, ok := s.handlers[req.Method]
	if !ok {
		return response{
			JSONRPC: "2.0",
			ID:      id,
			Error:   &Error{Code: CodeMethodNotFound, Message: fmt.Sprintf("unknown method %q", req.Method)},
		}, notify
	}
	if strings.HasPrefix(req.Method, "bookmarks.bound.") {
		if notify {
			return response{}, true
		}
		if b == nil || !b.accept(raw, trimmedID) {
			return response{JSONRPC: "2.0", ID: id, Error: invalidBound()}, false
		}
		ctx = context.WithValue(ctx, bookmarkSessionKey{}, b)
	}
	result, rpcErr := fn(ctx, req.Params)
	if rpcErr != nil {
		return response{JSONRPC: "2.0", ID: id, Error: rpcErr}, notify
	}
	return response{JSONRPC: "2.0", ID: id, Result: result}, notify
}

func writeResponse(out io.Writer, resp response) error {
	data, err := textsafe.MarshalJSON(resp, false)
	if err != nil {
		return err
	}
	data = append(data, '\n')
	_, err = out.Write(data)
	return err
}

func readLineLimited(r *bufio.Reader, maxBytes int) ([]byte, bool, error) {
	var buf []byte
	tooLarge := false
	for {
		frag, err := r.ReadSlice('\n')
		if !tooLarge {
			if len(buf)+len(frag) > maxBytes {
				tooLarge = true
				buf = buf[:0]
			} else {
				buf = append(buf, frag...)
			}
		}
		if errors.Is(err, bufio.ErrBufferFull) {
			continue
		}
		return buf, tooLarge, err
	}
}

func decodeParams(raw json.RawMessage, dst any) *Error {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil
	}
	dec := json.NewDecoder(bytes.NewReader(trimmed))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return &Error{Code: CodeInvalidParams, Message: present.Error(err)}
	}
	if err := dec.Decode(new(any)); err != io.EOF {
		return &Error{Code: CodeInvalidParams, Message: "params must be a single JSON object"}
	}
	return nil
}

func opErr(err error) *Error {
	if err == nil {
		return nil
	}
	if errors.Is(err, library.ErrJournalFull) {
		return &Error{Code: CodeJournalFull, Message: present.Error(err)}
	}
	return &Error{Code: CodeOperationFailed, Message: present.Error(err)}
}

func (s *Server) defaultLibrary(explicit string) string {
	if strings.TrimSpace(explicit) != "" {
		return explicit
	}
	return s.opts.Config.Library
}

func (s *Server) releaseIdentity() buildinfo.Identity {
	v := s.opts.Version
	if v == "" {
		v = "0.6.8"
	}
	return buildinfo.Current(v)
}

func validRPCRequestID(raw []byte) bool {
	if len(raw) == 0 {
		return false
	}
	if bytes.Equal(raw, []byte("null")) {
		return true
	}
	switch raw[0] {
	case '"':
		var s string
		return json.Unmarshal(raw, &s) == nil
	case '-', '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
		var n json.Number
		return json.Unmarshal(raw, &n) == nil && !strings.ContainsAny(string(raw), " \t\r\n")
	default:
		return false
	}
}
