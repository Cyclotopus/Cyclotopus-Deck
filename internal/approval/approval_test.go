package approval

import (
	"testing"
	"time"

	"agent-room/internal/adapter"
)

func TestResolver_AtomicValidation(t *testing.T) {
	var injected string
	res := NewResolver(func(session, input string) error {
		injected = session + ":" + input
		return nil
	})

	now := time.Now()
	req := &Request{
		ID:         "req-1",
		Session:    "ag-app-claude",
		Prompt:     "Do you want to proceed?",
		PromptHash: PromptHash("Do you want to proceed?"),
		CreatedAt:  now,
		ExpiresAt:  now.Add(5 * time.Minute),
	}
	res.Register(req)

	// Wrong hash must be rejected
	if err := res.Resolve("req-1", "bad-hash", "y\n"); err != ErrHashMismatch {
		t.Fatalf("expected ErrHashMismatch, got %v", err)
	}
	if injected != "" {
		t.Fatal("injector should not be called on hash mismatch")
	}

	// Valid resolution
	if err := res.Resolve("req-1", req.PromptHash, "y\n"); err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if injected != "ag-app-claude:y\n" {
		t.Errorf("unexpected injected value: %q", injected)
	}

	// Replay must be rejected
	if err := res.Resolve("req-1", req.PromptHash, "y\n"); err != ErrAlreadyResolved {
		t.Fatalf("expected ErrAlreadyResolved, got %v", err)
	}
}

func TestWatcher_Debounce(t *testing.T) {
	a := &adapter.Adapter{
		Detection: adapter.DetectionConfig{
			DebounceMs:     2000,
			ApprovalTTLSec: 60,
			PromptPatterns: []string{`(?i)proceed\?`},
		},
	}
	w := NewWatcher(a)
	t0 := time.Now()

	req1, ok, err := w.Check("ag-s1", "Proceed?", t0)
	if err != nil || !ok || req1 == nil {
		t.Fatalf("expected first prompt to trigger, got ok=%v err=%v", ok, err)
	}

	// Within debounce window -> suppressed
	_, ok, err = w.Check("ag-s1", "Proceed?", t0.Add(500*time.Millisecond))
	if err != nil || ok {
		t.Fatalf("expected second prompt within debounce to be suppressed, got ok=%v err=%v", ok, err)
	}

	// After debounce window -> triggers again
	req2, ok, err := w.Check("ag-s1", "Proceed?", t0.Add(3*time.Second))
	if err != nil || !ok || req2 == nil {
		t.Fatalf("expected prompt after debounce to trigger, got ok=%v err=%v", ok, err)
	}
}
