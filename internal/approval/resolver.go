package approval

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

var (
	ErrNotFound        = errors.New("approval_id not found")
	ErrAlreadyResolved = errors.New("approval already resolved")
	ErrExpired         = errors.New("approval expired (TTL exceeded)")
	ErrHashMismatch    = errors.New("prompt_hash mismatch")
)

// Injector writes approved input into a session's PTY.
type Injector func(session string, input string) error

// Resolver stores pending approvals and atomically validates approval_id, TTL,
// and prompt_hash before injecting input into the PTY.
type Resolver struct {
	mu       sync.Mutex
	pending  map[string]*Request
	injector Injector
	nowFunc  func() time.Time
}

// NewResolver creates a Resolver with the given PTY injector.
func NewResolver(injector Injector) *Resolver {
	return &Resolver{
		pending:  make(map[string]*Request),
		injector: injector,
		nowFunc:  time.Now,
	}
}

// Register stores a new pending approval request.
func (r *Resolver) Register(req *Request) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.pending[req.ID] = req
}

// Resolve validates approval_id, TTL, and prompt_hash atomically, then injects input.
func (r *Resolver) Resolve(approvalID, promptHash, input string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	req, ok := r.pending[approvalID]
	if !ok {
		return ErrNotFound
	}
	if req.Resolved {
		return ErrAlreadyResolved
	}
	if req.IsExpired(r.nowFunc()) {
		return ErrExpired
	}
	if req.PromptHash != promptHash {
		return ErrHashMismatch
	}

	if r.injector == nil {
		return fmt.Errorf("no PTY injector configured")
	}
	if err := r.injector(req.Session, input); err != nil {
		return fmt.Errorf("inject PTY input: %w", err)
	}

	req.Resolved = true
	return nil
}
