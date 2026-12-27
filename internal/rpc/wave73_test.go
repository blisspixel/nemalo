package rpc

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/blisspixel/nemalo/internal/app"
	"github.com/blisspixel/nemalo/internal/config"
	"github.com/blisspixel/nemalo/internal/discovery"
)

func TestWave73DiscoverySearchDefaultsGutenbergOrderToRelevance(t *testing.T) {
	catPath := filepath.Join(t.TempDir(), "pg_catalog.csv")
	csv := "Text#,Type,Issued,Title,Language,Authors,Subjects,LoCC,Bookshelves\n" +
		"11,Text,1865-11-26,Alice's Adventures in Wonderland,en,\"Carroll, Lewis\",Fantasy,PZ,Fiction\n"
	if err := os.WriteFile(catPath, []byte(csv), 0o600); err != nil {
		t.Fatal(err)
	}

	srv := New(Options{
		Config: config.Config{GutenbergCatalog: catPath},
		Service: app.Service{
			Providers: map[string]app.Searcher{"gutenberg": &discovery.Gutenberg{Catalog: catPath}},
		},
	})

	// Empty order must default to relevance before validating Gutenberg's allowed orders.
	raw, err := json.Marshal(map[string]any{"source": "gutenberg", "query": "alice"})
	if err != nil {
		t.Fatal(err)
	}
	res, rpcErr := srv.handleDiscoverySearch(context.Background(), raw)
	if rpcErr != nil {
		t.Fatalf("expected empty order on gutenberg search to default to relevance, got %+v", rpcErr)
	}
	page, ok := res.(discovery.Page)
	if !ok {
		t.Fatalf("expected discovery.Page, got %T", res)
	}
	if page.Order != discovery.OrderRelevance || len(page.Results) != 1 || page.Results[0].ID != "gutenberg:11" {
		t.Fatalf("unexpected gutenberg page: %+v", page)
	}

	// Explicitly requesting an unsupported order on Gutenberg remains rejected.
	badRaw, err := json.Marshal(map[string]any{"source": "gutenberg", "query": "alice", "order": discovery.OrderDownloads})
	if err != nil {
		t.Fatal(err)
	}
	if _, rpcErr := srv.handleDiscoverySearch(context.Background(), badRaw); rpcErr == nil || rpcErr.Code != CodeOperationFailed {
		t.Fatalf("expected CodeOperationFailed for order=downloads on gutenberg, got %+v", rpcErr)
	}
}
