package approval

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"time"
)

// PromptHash computes a normalized SHA-256 hex digest of a prompt block.
func PromptHash(prompt string) string {
	normalized := strings.TrimSpace(prompt)
	sum := sha256.Sum256([]byte(normalized))
	return hex.EncodeToString(sum[:])
}

// NewApprovalID generates a random 16-byte hex approval identifier.
func NewApprovalID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("generate approval_id: %w", err)
	}
	return hex.EncodeToString(b), nil
}

// Request represents a pending atomic approval for a PTY prompt.
type Request struct {
	ID         string
	Session    string
	Prompt     string
	PromptHash string
	CreatedAt  time.Time
	ExpiresAt  time.Time
	Resolved   bool
}

// IsExpired reports whether the approval request has exceeded its TTL.
func (r *Request) IsExpired(now time.Time) bool {
	return now.After(r.ExpiresAt)
}
