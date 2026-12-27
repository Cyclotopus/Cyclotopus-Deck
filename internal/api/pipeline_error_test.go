package api

import (
	"strings"
	"testing"
)

func TestFriendlyAgentError(t *testing.T) {
	got := friendlyAgentError("opencode: Error: Key limit exceeded (total limit). $0.00 of $0.00 used")
	if !strings.Contains(got, "limite zerado") || !strings.Contains(got, "Key limit exceeded") {
		t.Fatalf("expected hint plus original message, got %q", got)
	}
	if got := friendlyAgentError("boom"); got != "boom" {
		t.Fatalf("unknown errors pass through, got %q", got)
	}
}
