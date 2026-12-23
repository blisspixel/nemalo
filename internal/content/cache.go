package content

import (
	"container/list"
	"context"
	"sync"
	"sync/atomic"
)

// DefaultDerivationCacheBytes bounds the optional in-memory derived view cache
// used by long-lived MCP, RPC, and TUI sessions (64 MiB).
const DefaultDerivationCacheBytes int64 = 64 << 20

var (
	assetVerifyPassCount atomic.Int64
	epubExtractPassCount atomic.Int64
	pdfExtractPassCount  atomic.Int64
)

// AssetVerifyCount returns the cumulative number of asset byte-verification
// reads performed in this process (used by tests and benchmarks).
func AssetVerifyCount() int64 { return assetVerifyPassCount.Load() }

// EPUBExtractCount returns the cumulative number of EPUB extraction passes
// performed in this process (used by tests and benchmarks).
func EPUBExtractCount() int64 { return epubExtractPassCount.Load() }

// PDFExtractCount returns the cumulative number of PDF extraction passes
// performed in this process (used by tests and benchmarks).
func PDFExtractCount() int64 { return pdfExtractPassCount.Load() }

type cacheKey struct {
	kind           string
	sha256         string
	bytes          int64
	extractor      string
	representation string
}

type cacheEntry struct {
	key  cacheKey
	val  any
	size int64
}

type inflightCall struct {
	done    chan struct{}
	cancel  context.CancelFunc
	waiters int
	val     any
	err     error
}

// DerivationCache is a thread-safe, byte-bounded in-memory LRU cache with
// single-flight deduplication for immutable views derived from freshly
// verified asset bytes. It writes nothing to disk and keeps no reading record.
type DerivationCache struct {
	maxBytes  int64
	mu        sync.Mutex
	usedBytes int64
	lru       *list.List
	entries   map[cacheKey]*list.Element
	inflight  map[cacheKey]*inflightCall
	hits      atomic.Int64
	misses    atomic.Int64
}

// NewDerivationCache constructs an in-memory cache bounded to maxBytes.
// Non-positive sizes use DefaultDerivationCacheBytes.
func NewDerivationCache(maxBytes int64) *DerivationCache {
	if maxBytes <= 0 {
		maxBytes = DefaultDerivationCacheBytes
	}
	return &DerivationCache{
		maxBytes: maxBytes,
		lru:      list.New(),
		entries:  make(map[cacheKey]*list.Element),
		inflight: make(map[cacheKey]*inflightCall),
	}
}

// UsedBytes returns the current accounted byte usage of cached entries.
func (c *DerivationCache) UsedBytes() int64 {
	if c == nil {
		return 0
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.usedBytes
}

// EntryCount returns the number of entries currently held in the cache.
func (c *DerivationCache) EntryCount() int {
	if c == nil {
		return 0
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.entries)
}

// Hits returns the number of cache hits served by this instance.
func (c *DerivationCache) Hits() int64 {
	if c == nil {
		return 0
	}
	return c.hits.Load()
}

// Misses returns the number of cache misses observed by this instance.
func (c *DerivationCache) Misses() int64 {
	if c == nil {
		return 0
	}
	return c.misses.Load()
}

// getOrBuild looks up key after the caller has verified asset bytes on disk.
// Concurrent callers for the same key share one derivation via single-flight;
// failed or oversized derivations are never stored.
func (c *DerivationCache) getOrBuild(ctx context.Context, key cacheKey, build func(context.Context) (any, int64, error)) (any, error) {
	if c == nil {
		val, _, err := build(ctx)
		return val, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	c.mu.Lock()
	if elem, ok := c.entries[key]; ok {
		c.lru.MoveToFront(elem)
		val := elem.Value.(*cacheEntry).val
		c.mu.Unlock()
		c.hits.Add(1)
		return val, nil
	}
	if call, ok := c.inflight[key]; ok {
		call.waiters++
		c.mu.Unlock()
		c.hits.Add(1)
		return c.waitInflight(ctx, key, call)
	}

	buildCtx, cancel := context.WithCancel(context.WithoutCancel(ctx))
	if deadline, ok := ctx.Deadline(); ok {
		buildCtx, cancel = context.WithDeadline(context.WithoutCancel(ctx), deadline)
	}
	call := &inflightCall{
		done:    make(chan struct{}),
		cancel:  cancel,
		waiters: 1,
	}
	c.inflight[key] = call
	c.mu.Unlock()
	c.misses.Add(1)

	go func() {
		defer cancel()
		defer func() {
			if r := recover(); r != nil {
				c.finishInflight(key, call, nil, 0, errBudget)
				panic(r)
			}
		}()
		val, size, err := build(buildCtx)
		c.finishInflight(key, call, val, size, err)
	}()

	return c.waitInflight(ctx, key, call)
}

func (c *DerivationCache) waitInflight(ctx context.Context, key cacheKey, call *inflightCall) (any, error) {
	select {
	case <-call.done:
		return call.val, call.err
	case <-ctx.Done():
		c.mu.Lock()
		call.waiters--
		// Only cancel and clear shared derivation if no other caller is still waiting.
		if call.waiters <= 0 && c.inflight[key] == call {
			delete(c.inflight, key)
			call.cancel()
		}
		c.mu.Unlock()
		return nil, ctx.Err()
	}
}

func (c *DerivationCache) finishInflight(key cacheKey, call *inflightCall, val any, size int64, err error) {
	c.mu.Lock()
	if c.inflight[key] == call {
		delete(c.inflight, key)
	}
	call.val = val
	call.err = err
	if err == nil && val != nil && size > 0 && size <= c.maxBytes {
		if existing, ok := c.entries[key]; ok {
			old := existing.Value.(*cacheEntry)
			c.usedBytes -= old.size
			old.val = val
			old.size = size
			c.usedBytes += size
			c.lru.MoveToFront(existing)
		} else {
			elem := c.lru.PushFront(&cacheEntry{key: key, val: val, size: size})
			c.entries[key] = elem
			c.usedBytes += size
		}
		for c.usedBytes > c.maxBytes {
			back := c.lru.Back()
			if back == nil {
				break
			}
			evicted := back.Value.(*cacheEntry)
			c.lru.Remove(back)
			delete(c.entries, evicted.key)
			c.usedBytes -= evicted.size
		}
	}
	close(call.done)
	c.mu.Unlock()
}
