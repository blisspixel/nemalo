package rpc

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/blisspixel/nemalo/internal/app"
	"github.com/blisspixel/nemalo/internal/library"
)

type bookmarkSessionKey struct{}

// Owned by one synchronous Serve loop. Never copy into Server or Options.
type bookmarkSession struct {
	lastID       uint64
	target       library.BookmarkTarget
	handle       string
	until        time.Time
	receipt      library.BookmarkReceipt
	continuation string
	deadline     time.Time
}

func (b *bookmarkSession) clear() {
	*b = bookmarkSession{lastID: b.lastID}
}

func (b *bookmarkSession) dropReceipt() {
	b.receipt = library.BookmarkReceipt{}
	b.continuation = ""
	b.deadline = time.Time{}
}

// Some monotonic clocks stop during suspend. Expire on either clock.
func bookmarkExpired(now, deadline time.Time) bool {
	return !now.Before(deadline) || !now.UTC().Before(deadline.UTC())
}

func (b *bookmarkSession) expire(now time.Time) {
	if bookmarkExpired(now, b.until) {
		b.clear()
	} else if bookmarkExpired(now, b.deadline) {
		b.dropReceipt()
	}
}

func bookmarkHandle() string {
	var id [32]byte
	rand.Read(id[:])
	return hex.EncodeToString(id[:])
}

func invalidBound() *Error {
	return &Error{Code: CodeInvalidParams, Message: "invalid bound bookmark request"}
}

func staleBound() *Error {
	return &Error{Code: CodeOperationFailed, Message: "bookmark session unavailable or changed, review before continuing"}
}

func uncertainBound() *Error {
	return &Error{Code: CodeOperationFailed, Message: "bookmark outcome unconfirmed, check the original library before continuing"}
}

// Check exact decoded keys as decoding into a struct alone accepts duplicate
// and case-folded keys. All listed fields are mandatory and non-null.
func boundObject(raw []byte, keys string) bool {
	if !utf8.Valid(raw) {
		return false
	}
	want := make(map[string]bool)
	for _, key := range strings.Fields(keys) {
		want[key] = true
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	if tok, err := d.Token(); err != nil || tok != json.Delim('{') {
		return false
	}
	for d.More() {
		tok, err := d.Token()
		key, ok := tok.(string)
		if err != nil || !ok || !want[key] {
			return false
		}
		delete(want, key)
		var value json.RawMessage
		if d.Decode(&value) != nil || bytes.Equal(value, []byte("null")) {
			return false
		}
	}
	end, err := d.Token()
	return err == nil && end == json.Delim('}') && len(want) == 0
}

func (b *bookmarkSession) accept(raw, id []byte) bool {
	n, err := strconv.ParseUint(string(id), 10, 53)
	if err != nil || n <= b.lastID || !boundObject(raw, "jsonrpc id method params") {
		return false
	}
	b.lastID = n
	return true
}

type boundParams struct {
	Library          string `json:"library"`
	LibraryID        string `json:"library_id"`
	Target           string `json:"target"`
	AssetID          string `json:"asset_id"`
	Representation   string `json:"representation"`
	RepresentationID string `json:"representation_id"`
	Unit             int    `json:"unit"`
	Offset           int    `json:"offset"`
	Cursor           string `json:"cursor"`
	Prior            string `json:"prior_note"`
	Receipt          string `json:"receipt"`
	Text             string `json:"text"`
}

func (s *Server) boundHandler(op string) handlerFunc {
	keys := map[string]string{
		"bind":    "library library_id",
		"release": "target",
		"save":    "target library library_id asset_id representation representation_id unit offset cursor prior_note",
		"note":    "receipt text",
	}[op]
	return func(ctx context.Context, raw json.RawMessage) (any, *Error) {
		b, _ := ctx.Value(bookmarkSessionKey{}).(*bookmarkSession)
		var p boundParams
		if b == nil || !boundObject(raw, keys) || decodeParams(raw, &p) != nil {
			return nil, invalidBound()
		}
		// encoding/json replaces unpaired surrogates with U+FFFD. Reject
		// ambiguous identity and text to avoid silently substituting bytes.
		for _, value := range []string{p.Library, p.Prior, p.Text, p.Cursor} {
			if strings.ContainsRune(value, utf8.RuneError) {
				return nil, invalidBound()
			}
		}
		if ctx.Err() != nil {
			b.clear()
			return nil, staleBound()
		}
		b.expire(time.Now())
		switch op {
		case "bind":
			target, err := s.opts.Service.BindBookmarkTarget(ctx, p.Library, p.LibraryID)
			if err != nil || ctx.Err() != nil {
				return nil, staleBound()
			}
			b.clear()
			b.target, b.handle = target, bookmarkHandle()
			b.until = time.Now().Add(15 * time.Minute)
			return map[string]string{"target": b.handle}, nil
		case "release":
			if b.handle == "" || p.Target != b.handle {
				return nil, staleBound()
			}
			b.clear()
			return map[string]string{"status": "released"}, nil
		case "save":
			if b.handle == "" || p.Target != b.handle || !b.target.Matches(p.Library, p.LibraryID) {
				return nil, staleBound()
			}
			if p.AssetID == "" || p.Representation == "" || p.RepresentationID == "" {
				return nil, invalidBound()
			}
			// Burn the old save handle and continuation before entering the service.
			b.handle = ""
			b.dropReceipt()
			mark, receipt, err := s.opts.Service.SaveBoundBookmark(ctx, b.target, p.LibraryID, app.BookmarkSave{
				Library: p.Library, AssetID: p.AssetID, Representation: p.Representation,
				RepresentationID: p.RepresentationID, Unit: p.Unit, Offset: p.Offset, Cursor: p.Cursor,
			})
			if err != nil || ctx.Err() != nil {
				b.clear()
				if errors.Is(err, library.ErrBookmarkConflict) {
					return nil, staleBound()
				}
				return nil, uncertainBound()
			}
			now := time.Now()
			if bookmarkExpired(now, b.until) || mark.Note != p.Prior {
				b.clear()
				return map[string]string{"bookmark_id": mark.ID}, nil
			}
			b.handle = bookmarkHandle()
			b.receipt, b.continuation = receipt, bookmarkHandle()
			b.deadline = now.Add(time.Minute)
			return map[string]string{"bookmark_id": mark.ID, "target": b.handle, "receipt": b.continuation}, nil
		case "note":
			if b.continuation == "" || p.Receipt != b.continuation {
				return nil, staleBound()
			}
			receipt := b.receipt
			b.dropReceipt()
			mark, err := s.opts.Service.SetBoundBookmarkNote(ctx, receipt, p.Text)
			if err != nil || ctx.Err() != nil {
				b.clear()
				if errors.Is(err, library.ErrBookmarkConflict) {
					return nil, staleBound()
				}
				return nil, uncertainBound()
			}
			return map[string]string{"bookmark_id": mark.ID}, nil
		}
		return nil, invalidBound()
	}
}
