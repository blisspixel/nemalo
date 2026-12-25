package staging

import (
	"math"
	"testing"
	"time"
)

func TestWave54ArchiveDeadlineClamp(t *testing.T) {
	if got := archiveDeadline(math.MaxInt64); got != time.Hour {
		t.Fatalf("expected clamped archiveDeadline of 1h on MaxInt64, got %v", got)
	}
	if got := archiveDeadline(-10); got != 10*time.Minute {
		t.Fatalf("expected 10m on negative size, got %v", got)
	}
}
