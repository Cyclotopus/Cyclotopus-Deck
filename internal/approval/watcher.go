package approval

import (
	"time"

	"agent-room/internal/adapter"
)

// Watcher evaluates pane output against an adapter's detection rules with debounce.
type Watcher struct {
	Adapter    *adapter.Adapter
	Debounce   time.Duration
	lastPrompt time.Time
	lastHash   string
}

// NewWatcher creates a Watcher configured from an Adapter's detection settings.
func NewWatcher(a *adapter.Adapter) *Watcher {
	debounce := time.Duration(a.Detection.DebounceMs) * time.Millisecond
	if debounce <= 0 {
		debounce = 1500 * time.Millisecond
	}
	return &Watcher{
		Adapter:  a,
		Debounce: debounce,
	}
}

// Check inspects pane output and returns a new approval Request if a prompt is detected
// and not suppressed by debounce.
func (w *Watcher) Check(session, output string, now time.Time) (*Request, bool, error) {
	if !adapter.MatchPrompt(w.Adapter, output) {
		return nil, false, nil
	}

	h := PromptHash(output)
	if h == w.lastHash && now.Sub(w.lastPrompt) < w.Debounce {
		return nil, false, nil
	}

	id, err := NewApprovalID()
	if err != nil {
		return nil, false, err
	}

	ttl := time.Duration(w.Adapter.Detection.ApprovalTTLSec) * time.Second
	if ttl <= 0 {
		ttl = 600 * time.Second
	}

	w.lastPrompt = now
	w.lastHash = h

	req := &Request{
		ID:         id,
		Session:    session,
		Prompt:     output,
		PromptHash: h,
		CreatedAt:  now,
		ExpiresAt:  now.Add(ttl),
	}
	return req, true, nil
}
