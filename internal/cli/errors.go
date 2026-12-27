package cli

import (
	"context"
	"errors"
	"net"
	"os"
	"strings"

	"github.com/blisspixel/nemalo/internal/assessment"
	"github.com/blisspixel/nemalo/internal/config"
	"github.com/blisspixel/nemalo/internal/content"
	"github.com/blisspixel/nemalo/internal/library"
	"github.com/blisspixel/nemalo/internal/release"
	"github.com/blisspixel/nemalo/internal/safeio"
)

// classifyError maps a CLI failure to a stable machine-readable error_code for
// JSON envelopes. See docs/FORMATS.md for the documented code table.
func classifyError(err error, data any, exitCode int) string {
	if err == nil {
		return ""
	}
	var cfgErr *config.Error
	if errors.As(err, &cfgErr) {
		return "config_error"
	}
	var usageErr release.UsageError
	if errors.As(err, &usageErr) {
		return "invalid_usage"
	}
	msg := strings.ToLower(err.Error())
	if strings.Contains(msg, "requires an interactive terminal") {
		return "terminal_required"
	}
	if exitCode == 2 {
		if strings.Contains(msg, "continuation") || strings.Contains(msg, "cursor") {
			return "invalid_cursor"
		}
		return "invalid_usage"
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return "cancelled"
	}
	if _, ok := library.MissingLibraryPath(err); ok {
		return "missing_library"
	}
	var notInit *library.NotInitialized
	if errors.As(err, &notInit) || errors.Is(err, library.ErrNeedsInit) || strings.Contains(msg, "not an initialized library") || strings.Contains(msg, "requires an initialized library") {
		return "not_initialized"
	}
	if errors.Is(err, library.ErrBusy) || errors.Is(err, safeio.ErrLocked) || strings.Contains(msg, "another acquisition is writing") {
		return "busy"
	}
	if errors.Is(err, library.ErrStateReview) {
		return "needs_review"
	}
	if errors.Is(err, library.ErrJournalFull) {
		return "journal_full"
	}
	if errors.Is(err, os.ErrPermission) || strings.Contains(msg, "must stay outside .nemalo") || strings.Contains(msg, "outside .nemalo") || strings.Contains(msg, "outside the library control") || strings.Contains(msg, "outside a library control") || strings.Contains(msg, "outside library assets") {
		return "permission_denied"
	}
	if strings.Contains(msg, "invalid continuation") || strings.Contains(msg, "stale") || strings.Contains(msg, "belongs to another asset") {
		return "invalid_cursor"
	}
	if code := classifyContentResult(data); code != "" {
		return code
	}
	if errors.Is(err, assessment.ErrLimit) || strings.Contains(msg, "budget") || strings.Contains(msg, "limit exceeded") {
		return "budget_exceeded"
	}
	if errors.Is(err, os.ErrNotExist) || strings.Contains(msg, "not present in catalog") || strings.Contains(msg, "no bookmark is saved") || strings.Contains(msg, "not found") {
		return "not_found"
	}
	var netErr net.Error
	if errors.As(err, &netErr) || strings.Contains(msg, "http ") || strings.Contains(msg, "rate limit") || strings.Contains(msg, "unreachable") {
		return "network_error"
	}
	if strings.Contains(msg, "unsupported") || strings.Contains(msg, "acsm") || strings.Contains(msg, "protected loan") {
		return "unsupported"
	}
	if errors.Is(err, library.ErrPlanChanged) || errors.Is(err, library.ErrNarrationPlanChanged) || errors.Is(err, library.ErrNotesPlanChanged) ||
		strings.Contains(msg, "plan digest") || strings.Contains(msg, "plan does not match") ||
		strings.Contains(msg, "changed since") || strings.Contains(msg, "changed during") ||
		strings.Contains(msg, "plan changed") {
		return "changed_source"
	}
	return "operation_failed"
}

func classifyContentResult(data any) string {
	r, ok := data.(content.Result)
	if !ok {
		return ""
	}
	switch r.Status {
	case "budget_exceeded":
		return "budget_exceeded"
	case "missing_asset":
		return "not_found"
	case "stale_reference":
		return "invalid_cursor"
	case "changed_source":
		return "changed_source"
	case "unsupported_extraction", "unsupported_representation":
		return "unsupported"
	case "cancelled":
		return "cancelled"
	case "invalid_request":
		return "invalid_usage"
	}
	return ""
}
