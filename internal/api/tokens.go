package api

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"sync"
)

// TokenUsage stores accumulated input/output token counts for a single agent.
type TokenUsage struct {
	AgentID      string `json:"agent_id"`
	InputTokens  int    `json:"input_tokens"`
	OutputTokens int    `json:"output_tokens"`
	Estimated    bool   `json:"estimated"`
	Calls        int    `json:"calls"`
}

var tokensMu sync.Mutex

func supportsExactTokens(agentID string) bool {
	switch agentID {
	case "antigravity", "claude-code", "codex":
		return true
	default:
		return false
	}
}

func estimateTokens(text string) int {
	n := len([]rune(text))
	if n == 0 {
		return 0
	}
	est := n / 4
	if est == 0 {
		est = 1
	}
	return est
}

func (s *Server) tokensPath() string {
	return filepath.Join(filepath.Dir(s.historyPath), "tokens.json")
}

func (s *Server) loadTokens() map[string]TokenUsage {
	out := make(map[string]TokenUsage)
	data, err := os.ReadFile(s.tokensPath())
	if err != nil {
		return out
	}
	_ = json.Unmarshal(data, &out)
	return out
}

func (s *Server) recordTokens(agentID string, inputTokens, outputTokens int, estimated bool) {
	tokensMu.Lock()
	defer tokensMu.Unlock()

	all := s.loadTokens()
	u := all[agentID]
	u.AgentID = agentID
	u.InputTokens += inputTokens
	u.OutputTokens += outputTokens
	u.Estimated = u.Estimated || estimated
	u.Calls++
	all[agentID] = u

	_ = os.MkdirAll(filepath.Dir(s.tokensPath()), 0o755)
	if data, err := json.MarshalIndent(all, "", "  "); err == nil {
		_ = os.WriteFile(s.tokensPath(), data, 0o644)
	}
}

func (s *Server) handleTokens(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	tokensMu.Lock()
	all := s.loadTokens()
	tokensMu.Unlock()
	writeJSON(w, http.StatusOK, all)
}
