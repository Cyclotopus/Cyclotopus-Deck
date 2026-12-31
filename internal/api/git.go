package api

import (
	"encoding/json"
	"net/http"
	"os/exec"
	"strings"
)

// handleGitCommit commits everything in the project folder with the given
// message and optionally pushes. One click, explicit message from the user.
func (s *Server) handleGitCommit(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Dir     string `json:"dir"`
		Message string `json:"message"`
		Push    bool   `json:"push"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Dir == "" || strings.TrimSpace(req.Message) == "" {
		http.Error(w, "informe pasta e mensagem do commit", http.StatusBadRequest)
		return
	}
	run := func(args ...string) (string, error) {
		out, err := exec.Command("git", append([]string{"-C", req.Dir}, args...)...).CombinedOutput()
		return strings.TrimSpace(string(out)), err
	}
	if out, err := run("add", "-A"); err != nil {
		http.Error(w, out, http.StatusBadRequest)
		return
	}
	out, err := run("commit", "-m", req.Message)
	if err != nil {
		http.Error(w, out, http.StatusBadRequest)
		return
	}
	result := out
	if req.Push {
		out, err = run("push")
		if err != nil {
			http.Error(w, out, http.StatusBadRequest)
			return
		}
		result += "\n" + out
	}
	writeJSON(w, http.StatusOK, map[string]string{"result": result})
}
