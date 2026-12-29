package api

import (
	"net/http"
	"os/exec"
	"strings"
)

// handleDiff returns the working tree diff of the active project folder,
// plus untracked file names. Small and auditable on purpose: the backend
// shells out to git diff and the UI renders the hunks, no diff library.
func (s *Server) handleDiff(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	dir := r.URL.Query().Get("dir")
	if dir == "" {
		http.Error(w, "informe a pasta do projeto", http.StatusBadRequest)
		return
	}
	if out, err := exec.Command("git", "-C", dir, "rev-parse", "--is-inside-work-tree").Output(); err != nil || strings.TrimSpace(string(out)) != "true" {
		writeJSON(w, http.StatusOK, map[string]any{"is_git": false, "diff": "", "untracked": []string{}})
		return
	}
	diffOut, _ := exec.Command("git", "-C", dir, "diff", "HEAD").Output()
	statusOut, _ := exec.Command("git", "-C", dir, "status", "--porcelain").Output()
	untracked := []string{}
	for _, line := range strings.Split(string(statusOut), "\n") {
		if strings.HasPrefix(line, "?? ") {
			untracked = append(untracked, strings.TrimPrefix(line, "?? "))
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"is_git":    true,
		"diff":      string(diffOut),
		"untracked": untracked,
	})
}
