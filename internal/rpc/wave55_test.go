package rpc

import (
	"context"
	"encoding/json"
	"testing"
)

func TestWave55AcquisitionStartMaxBytesValidation(t *testing.T) {
	srv := New(Options{NetworkEnabled: true})
	negParams := json.RawMessage(`{"source_id":"archive:test","source_file":"book.epub","output":"/tmp/nonexistent-nemalo-out","max_bytes":-1}`)
	if _, err := srv.handleAcquisitionStart(context.Background(), negParams); err == nil || err.Code != CodeInvalidParams {
		t.Fatalf("expected CodeInvalidParams for negative max_bytes, got %+v", err)
	}

	// max_bytes: 0 defaults to acquisition.DefaultMaxBytes instead of failing param validation.
	zeroParams := json.RawMessage(`{"source_id":"archive:test","source_file":"book.epub","output":"/tmp/nonexistent-nemalo-out","max_bytes":0}`)
	_, err := srv.handleAcquisitionStart(context.Background(), zeroParams)
	if err != nil && err.Code == CodeInvalidParams {
		t.Fatalf("expected max_bytes=0 to default instead of returning CodeInvalidParams, got %+v", err)
	}
}
