package api

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/creack/pty"

	"agent-room"
	"agent-room/internal/adapter"
	"agent-room/internal/approval"
	"agent-room/internal/voice"
)

// SessionView is the JSON representation of a managed agent session.
type SessionView struct {
	ID         string `json:"id"`
	AgentID    string `json:"agent_id"`
	AgentName  string `json:"agent_name"`
	Repo       string `json:"repo"`
	Status     string `json:"status"` // running | waiting_approval | exited
	Output     string `json:"output"`
	ApprovalID string `json:"approval_id,omitempty"`
	PromptHash string `json:"prompt_hash,omitempty"`
	PromptText string `json:"prompt_text,omitempty"`
}

type managedSession struct {
	id         string
	adapter    *adapter.Adapter
	repo       string
	cmd        *exec.Cmd
	ptyFile    *os.File
	watcher    *approval.Watcher
	status     string
	lines      []string
	rawBuf     []byte
	pendingReq *approval.Request
	mu         sync.Mutex
}

// Server hosts the local HTTP/SSE API and embedded Web Cockpit UI.
type Server struct {
	adaptersDir      string
	webFS            fs.FS
	historyPath      string
	voiceHistoryPath string
	logsDir          string
	mu               sync.RWMutex
	sessions         map[string]*managedSession
	resolver         *approval.Resolver
	voiceMgr         *voice.Manager
	sseClients       map[chan string]struct{}
	sseMu            sync.Mutex
}

// HistoryEntry stores a resumable project+agent session on disk.
type HistoryEntry struct {
	AgentID   string    `json:"agent_id"`
	AgentName string    `json:"agent_name"`
	Repo      string    `json:"repo"`
	Workdir   string    `json:"workdir"`
	LastUsed  time.Time `json:"last_used"`
}

// VoiceEntry stores a transcribed voice command or prompt sent to an agent.
type VoiceEntry struct {
	ID        string    `json:"id"`
	Timestamp time.Time `json:"timestamp"`
	AgentID   string    `json:"agent_id"`
	Repo      string    `json:"repo"`
	Text      string    `json:"text"`
	Response  string    `json:"response,omitempty"`
	Source    string    `json:"source"`
}

// NewServer creates a local Cockpit API server.
func NewServer(adaptersDir, webDir string) (*Server, error) {
	home, _ := os.UserHomeDir()
	baseDir := filepath.Join(home, ".agent-room")
	var webFS fs.FS = os.DirFS(webDir)
	if _, err := os.Stat(webDir); err != nil {
		if sub, err := fs.Sub(agentroom.EmbeddedAssets, "web"); err == nil {
			webFS = sub
		}
	}
	s := &Server{
		adaptersDir:      adaptersDir,
		webFS:            webFS,
		historyPath:      filepath.Join(baseDir, "history.json"),
		voiceHistoryPath: filepath.Join(baseDir, "voice-history.json"),
		logsDir:          filepath.Join(baseDir, "logs"),
		sessions:         make(map[string]*managedSession),
		voiceMgr:         voice.NewManager(),
		sseClients:       make(map[chan string]struct{}),
	}
	s.resolver = approval.NewResolver(s.injectPTY)
	return s, nil
}

func (s *Server) injectPTY(sessionID, input string) error {
	s.mu.RLock()
	sess, ok := s.sessions[sessionID]
	s.mu.RUnlock()
	if !ok {
		return fmt.Errorf("session %s not found", sessionID)
	}
	_, err := sess.ptyFile.Write([]byte(input))
	if err == nil {
		sess.mu.Lock()
		sess.status = "running"
		sess.pendingReq = nil
		sess.mu.Unlock()
		s.broadcast("update")
	}
	return err
}

func (s *Server) broadcast(event string) {
	s.sseMu.Lock()
	defer s.sseMu.Unlock()
	for ch := range s.sseClients {
		select {
		case ch <- event:
		default:
		}
	}
}

// Handler returns the HTTP handler for the Cockpit API and UI.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/adapters", s.handleAdapters)
	mux.HandleFunc("/api/history", s.handleHistory)
	mux.HandleFunc("/api/pick-folder", s.handlePickFolder)
	mux.HandleFunc("/api/clone-repo", s.handleCloneRepo)
	mux.HandleFunc("/api/projects", s.handleProjects)
	mux.HandleFunc("/api/projects/active", s.handleProjectActive)
	mux.HandleFunc("/api/projects/delete", s.handleProjectDelete)
	mux.HandleFunc("/api/projects/stack", s.handleProjectStack)
	mux.HandleFunc("/api/voice/status", s.handleVoiceStatus)
	mux.HandleFunc("/api/voice/download", s.handleVoiceDownload)
	mux.HandleFunc("/api/voice/model", s.handleVoiceModel)
	mux.HandleFunc("/api/voice/transcribe", s.handleVoiceTranscribe)
	mux.HandleFunc("/api/voice/history", s.handleVoiceHistory)
	mux.HandleFunc("/api/voice/history/export", s.handleVoiceHistoryExport)
	mux.HandleFunc("/api/sessions", s.handleSessions)
	mux.HandleFunc("/api/sessions/", s.handleSessionAction)
	mux.HandleFunc("/api/maestro", s.handleMaestro)
	mux.HandleFunc("/api/chat", s.handleChat)
	mux.HandleFunc("/api/skills", s.handleSkills)
	mux.HandleFunc("/api/pipeline", s.handlePipeline)
	mux.HandleFunc("/api/mcp", s.handleMCP)
	mux.HandleFunc("/api/diff", s.handleDiff)
	mux.HandleFunc("/api/preview", s.handlePreview)
	mux.HandleFunc("/api/reports", s.handleReports)
	mux.HandleFunc("/api/git/commit", s.handleGitCommit)
	mux.HandleFunc("/api/tokens", s.handleTokens)
	mux.HandleFunc("/api/events", s.handleSSE)
	mux.Handle("/", http.FileServer(http.FS(s.webFS)))
	return originGuard(mux)
}

func originGuard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			origin := r.Header.Get("Origin")
			if origin != "" &&
				!strings.HasPrefix(origin, "http://127.0.0.1") &&
				!strings.HasPrefix(origin, "http://localhost") {
				http.Error(w, "forbidden origin", http.StatusForbidden)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) handleVoiceStatus(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.voiceMgr.GetStatus())
}

func (s *Server) handleVoiceDownload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if err := s.voiceMgr.StartDownload(); err != nil {
		http.Error(w, err.Error(), http.StatusConflict)
		return
	}
	writeJSON(w, http.StatusAccepted, s.voiceMgr.GetStatus())
}

func (s *Server) handleVoiceModel(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if err := s.voiceMgr.RemoveModel(); err != nil {
		http.Error(w, err.Error(), http.StatusConflict)
		return
	}
	writeJSON(w, http.StatusOK, s.voiceMgr.GetStatus())
}

func (s *Server) handleVoiceTranscribe(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	tmp, err := os.CreateTemp("", "cockpit-voice-*.wav")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.ReadFrom(r.Body); err != nil {
		_ = tmp.Close()
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	_ = tmp.Close()

	text, err := s.voiceMgr.TranscribeWAV(tmp.Name())
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"text": text})
}

func (s *Server) handleSessionLog(w http.ResponseWriter, r *http.Request) {
	agentID := r.URL.Query().Get("agent_id")
	repo := r.URL.Query().Get("repo")
	if agentID == "" || repo == "" {
		writeJSON(w, http.StatusOK, map[string]string{"log": ""})
		return
	}
	p := filepath.Join(s.logsDir, fmt.Sprintf("%s-%s.txt", agentID, repo))
	data, err := os.ReadFile(p)
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]string{"log": ""})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"log": string(data)})
}

func (s *Server) appendSessionLog(agentID, repo, text string) {
	if strings.TrimSpace(text) == "" {
		return
	}
	_ = os.MkdirAll(s.logsDir, 0o755)
	p := filepath.Join(s.logsDir, fmt.Sprintf("%s-%s.txt", agentID, repo))
	f, err := os.OpenFile(p, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	_, _ = f.WriteString(text + "\n")
}

func (s *Server) loadVoiceHistory() []VoiceEntry {
	data, err := os.ReadFile(s.voiceHistoryPath)
	if err != nil {
		return []VoiceEntry{}
	}
	var entries []VoiceEntry
	if err := json.Unmarshal(data, &entries); err != nil {
		return []VoiceEntry{}
	}
	return entries
}

func (s *Server) saveVoiceHistory(entries []VoiceEntry) {
	_ = os.MkdirAll(filepath.Dir(s.voiceHistoryPath), 0o755)
	if data, err := json.MarshalIndent(entries, "", "  "); err == nil {
		_ = os.WriteFile(s.voiceHistoryPath, data, 0o644)
	}
}

func (s *Server) handleVoiceHistory(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, s.loadVoiceHistory())

	case http.MethodPost:
		var req struct {
			AgentID  string `json:"agent_id"`
			Repo     string `json:"repo"`
			Text     string `json:"text"`
			Response string `json:"response"`
			Source   string `json:"source"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}
		entries := s.loadVoiceHistory()
		entry := VoiceEntry{
			ID:        fmt.Sprintf("v-%d", time.Now().UnixNano()),
			Timestamp: time.Now(),
			AgentID:   req.AgentID,
			Repo:      req.Repo,
			Text:      req.Text,
			Response:  req.Response,
			Source:    req.Source,
		}
		entries = append([]VoiceEntry{entry}, entries...)
		s.saveVoiceHistory(entries)
		writeJSON(w, http.StatusCreated, entry)

	case http.MethodDelete:
		id := r.URL.Query().Get("id")
		if id != "" {
			entries := s.loadVoiceHistory()
			filtered := make([]VoiceEntry, 0, len(entries))
			for _, e := range entries {
				if e.ID != id {
					filtered = append(filtered, e)
				}
			}
			s.saveVoiceHistory(filtered)
			w.WriteHeader(http.StatusNoContent)
			return
		}

		var body struct {
			IDs []string `json:"ids"`
		}
		if r.Body != nil {
			_ = json.NewDecoder(r.Body).Decode(&body)
		}
		if len(body.IDs) > 0 {
			delSet := make(map[string]bool, len(body.IDs))
			for _, i := range body.IDs {
				delSet[i] = true
			}
			entries := s.loadVoiceHistory()
			filtered := make([]VoiceEntry, 0, len(entries))
			for _, e := range entries {
				if !delSet[e.ID] {
					filtered = append(filtered, e)
				}
			}
			s.saveVoiceHistory(filtered)
			w.WriteHeader(http.StatusNoContent)
			return
		}

		_ = os.Remove(s.voiceHistoryPath)
		w.WriteHeader(http.StatusNoContent)

	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleVoiceHistoryExport(w http.ResponseWriter, r *http.Request) {
	format := strings.ToLower(r.URL.Query().Get("format"))
	if format == "" {
		format = "md"
	}
	mode := strings.ToLower(r.URL.Query().Get("mode"))
	entries := s.loadVoiceHistory()

	switch format {
	case "json":
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Content-Disposition", `attachment; filename="voice-history.json"`)
		_ = json.NewEncoder(w).Encode(entries)
	case "txt":
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Header().Set("Content-Disposition", `attachment; filename="voice-history.txt"`)
		for _, e := range entries {
			_, _ = fmt.Fprintf(w, "[%s] (%s / %s) %s\n", e.Timestamp.Format("2006-01-02 15:04:05"), e.AgentID, e.Repo, e.Text)
			if mode == "all" && e.Response != "" {
				_, _ = fmt.Fprintf(w, "Resposta:\n%s\n---\n", e.Response)
			}
		}
	default:
		w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
		w.Header().Set("Content-Disposition", `attachment; filename="voice-history.md"`)
		_, _ = fmt.Fprintln(w, "# Histórico de Voz e Pedidos")
		_, _ = fmt.Fprintln(w)
		for _, e := range entries {
			_, _ = fmt.Fprintf(w, "- **%s** | `%s` (`%s`): %s\n", e.Timestamp.Format("2006-01-02 15:04:05"), e.AgentID, e.Repo, e.Text)
			if mode == "all" && e.Response != "" {
				_, _ = fmt.Fprintf(w, "\n  ```text\n  %s\n  ```\n\n", strings.ReplaceAll(e.Response, "\n", "\n  "))
			}
		}
	}
}

func (s *Server) handleCloneRepo(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var body struct {
		URL string `json:"url"`
		// Dest is the parent folder chosen by the user; the repository is
		// cloned inside it. Empty keeps the legacy ~/.agent-room/repos.
		Dest string `json:"dest"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || strings.TrimSpace(body.URL) == "" {
		http.Error(w, "URL do repositório é obrigatória", http.StatusBadRequest)
		return
	}
	rawURL := strings.TrimSpace(body.URL)
	repoName := strings.TrimSuffix(filepath.Base(rawURL), ".git")
	if repoName == "" || repoName == "." || repoName == "/" {
		http.Error(w, "URL inválida", http.StatusBadRequest)
		return
	}

	parent := strings.TrimSpace(body.Dest)
	if parent == "" {
		http.Error(w, "escolha a pasta de destino antes de clonar; nada é clonado na pasta do executável", http.StatusBadRequest)
		return
	}
	if st, err := os.Stat(parent); err != nil || !st.IsDir() {
		http.Error(w, fmt.Sprintf("a pasta de destino %q não existe; escolha uma pasta existente para clonar dentro dela", parent), http.StatusBadRequest)
		return
	}
	dest := filepath.Join(parent, repoName)
	if _, err := os.Stat(dest); os.IsNotExist(err) {
		_ = os.MkdirAll(filepath.Dir(dest), 0o755)
		cmd := exec.Command("git", "clone", rawURL, dest)
		if out, err := cmd.CombinedOutput(); err != nil {
			http.Error(w, fmt.Sprintf("git clone falhou: %v (%s)", err, strings.TrimSpace(string(out))), http.StatusBadRequest)
			return
		}
	}
	writeJSON(w, http.StatusOK, map[string]string{"path": dest, "repo": repoName})
}

func (s *Server) handlePickFolder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	cmd := exec.Command("osascript", "-e", `POSIX path of (choose folder with prompt "Selecione a pasta do projeto")`)
	out, err := cmd.Output()
	if err != nil {
		// User cancelled or osascript unavailable
		writeJSON(w, http.StatusOK, map[string]string{"path": ""})
		return
	}
	path := strings.Trim(string(out), "\r\n")
	path = strings.TrimRight(path, "/")
	writeJSON(w, http.StatusOK, map[string]string{"path": path})
}

func (s *Server) handleHistory(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		entries := s.loadHistory()
		writeJSON(w, http.StatusOK, entries)
	case http.MethodDelete:
		agentID := r.URL.Query().Get("agent_id")
		repo := r.URL.Query().Get("repo")
		workdir := r.URL.Query().Get("workdir")
		if agentID != "" {
			entries := s.loadHistory()
			filtered := make([]HistoryEntry, 0, len(entries))
			for _, e := range entries {
				if e.AgentID == agentID && e.Repo == repo && e.Workdir == workdir {
					continue
				}
				filtered = append(filtered, e)
			}
			_ = os.MkdirAll(filepath.Dir(s.historyPath), 0o755)
			if data, err := json.MarshalIndent(filtered, "", "  "); err == nil {
				_ = os.WriteFile(s.historyPath, data, 0o644)
			}
			w.WriteHeader(http.StatusNoContent)
			return
		}
		_ = os.Remove(s.historyPath)
		w.WriteHeader(http.StatusNoContent)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) loadHistory() []HistoryEntry {
	data, err := os.ReadFile(s.historyPath)
	if err != nil {
		return []HistoryEntry{}
	}
	var entries []HistoryEntry
	if err := json.Unmarshal(data, &entries); err != nil {
		return []HistoryEntry{}
	}
	return entries
}

func (s *Server) saveHistory(entry HistoryEntry) {
	entries := s.loadHistory()
	filtered := make([]HistoryEntry, 0, len(entries)+1)
	filtered = append(filtered, entry)
	for _, e := range entries {
		if e.AgentID == entry.AgentID && e.Repo == entry.Repo && e.Workdir == entry.Workdir {
			continue
		}
		filtered = append(filtered, e)
		if len(filtered) >= 20 {
			break
		}
	}
	_ = os.MkdirAll(filepath.Dir(s.historyPath), 0o755)
	if data, err := json.MarshalIndent(filtered, "", "  "); err == nil {
		_ = os.WriteFile(s.historyPath, data, 0o644)
	}
}

func (s *Server) handleAdapters(w http.ResponseWriter, r *http.Request) {
	adapters, err := s.loadAdapters()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	type item struct {
		ID            string `json:"id"`
		Name          string `json:"name"`
		Binary        string `json:"binary"`
		Installed     bool   `json:"installed"`
		Authenticated bool   `json:"authenticated"`
		ExactTokens   bool   `json:"exact_tokens"`
	}
	var out []item
	for _, res := range adapter.Detect(adapters) {
		auth := false
		if res.Installed {
			auth = checkAgentAuth(res.Adapter.Agent.ID)
		}
		out = append(out, item{
			ID:            res.Adapter.Agent.ID,
			Name:          res.Adapter.Agent.Name,
			Binary:        res.Adapter.Agent.Binary,
			Installed:     res.Installed,
			Authenticated: auth,
			ExactTokens:   supportsExactTokens(res.Adapter.Agent.ID),
		})
	}
	writeJSON(w, http.StatusOK, out)
}

func checkAgentAuth(agentID string) bool {
	home, _ := os.UserHomeDir()
	exists := func(parts ...string) bool {
		_, err := os.Stat(filepath.Join(append([]string{home}, parts...)...))
		return err == nil
	}
	switch agentID {
	case "antigravity", "opencode", "hermes":
		return true
	case "claude-code":
		return exists(".claude", ".credentials.json") || os.Getenv("ANTHROPIC_API_KEY") != ""
	case "codex":
		return exists(".codex", "auth.json") || os.Getenv("OPENAI_API_KEY") != ""
	case "gemini-cli":
		hasGCP := os.Getenv("GOOGLE_CLOUD_PROJECT") != "" || os.Getenv("GOOGLE_CLOUD_PROJECT_ID") != ""
		return os.Getenv("GEMINI_API_KEY") != "" || (exists(".gemini", "oauth_creds.json") && hasGCP)
	case "github-copilot":
		return exists(".config", "gh", "hosts.yml")
	case "grok-build":
		return os.Getenv("XAI_API_KEY") != ""
	case "kimi-code":
		return os.Getenv("MOONSHOT_API_KEY") != ""
	case "qwen-code":
		return os.Getenv("DASHSCOPE_API_KEY") != ""
	default:
		return false
	}
}

func (s *Server) loadAdapters() ([]*adapter.Adapter, error) {
	if _, err := os.Stat(s.adaptersDir); err == nil {
		return adapter.LoadDir(s.adaptersDir)
	}
	sub, err := fs.Sub(agentroom.EmbeddedAssets, "adapters")
	if err != nil {
		return nil, err
	}
	return adapter.LoadFS(sub)
}

func (s *Server) handleChat(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		AgentID    string `json:"agent_id"`
		Workdir    string `json:"workdir"`
		Prompt     string `json:"prompt"`
		Autonomous bool   `json:"autonomous"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	prompt := strings.TrimSpace(req.Prompt)
	if prompt == "" {
		http.Error(w, "prompt vazio", http.StatusBadRequest)
		return
	}
	wd := strings.Trim(req.Workdir, "\r\n")
	if wd != "" {
		st, err := os.Stat(wd)
		if err != nil {
			http.Error(w, fmt.Sprintf("erro ao acessar diretório %q: %v", wd, err), http.StatusBadRequest)
			return
		}
		if !st.IsDir() {
			http.Error(w, fmt.Sprintf("o caminho não é um diretório: %q", wd), http.StatusBadRequest)
			return
		}
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Minute)
	defer cancel()
	out, err := s.runHeadlessChat(ctx, req.AgentID, wd, prompt, req.Autonomous)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"text": out})
}

func (s *Server) runHeadlessChat(ctx context.Context, agentID, workdir, prompt string, autonomous bool) (string, error) {
	adapters, err := s.loadAdapters()
	if err != nil {
		return "", err
	}
	var target *adapter.Adapter
	for _, a := range adapters {
		if a.Agent.ID == agentID {
			target = a
			break
		}
	}
	if target == nil {
		return "", fmt.Errorf("adapter %q not found", agentID)
	}
	if len(target.Agent.ChatArgs) == 0 {
		return "", fmt.Errorf("agente %q não possui chat_args configurado para modo headless", agentID)
	}
	if _, err := exec.LookPath(target.Agent.Binary); err != nil {
		return "", fmt.Errorf("binary %q not found in PATH", target.Agent.Binary)
	}

	if workdir == "" {
		workdir, _ = os.Getwd()
	}
	args := chatCommandArgs(target, prompt, autonomous)

	if info, err := os.Stat(workdir); err != nil || !info.IsDir() {
		return "", fmt.Errorf("a pasta do projeto não está acessível (%s); ela pode ter sido movida, renomeada ou excluída. Reabra o projeto e rode de novo", workdir)
	}
	cmd := exec.CommandContext(ctx, target.Agent.Binary, args...)
	cmd.Dir = workdir
	// A killed agent can leave children holding the stdout pipe open, which
	// would block cmd.Run long past the step timeout. WaitDelay bounds that.
	cmd.WaitDelay = 5 * time.Second
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		errOut := strings.TrimSpace(stripANSI(stderr.String()))
		if errOut == "" {
			errOut = strings.TrimSpace(stripANSI(stdout.String()))
		}
		if errOut != "" {
			return "", fmt.Errorf("%s: %s", target.Agent.ID, errOut)
		}
		return "", fmt.Errorf("%s failed: %w", target.Agent.ID, err)
	}

	text := strings.TrimSpace(stripANSI(stdout.String()))
	if text == "" {
		text = strings.TrimSpace(stripANSI(stderr.String()))
	}
	s.recordTokens(target.Agent.ID, estimateTokens(prompt), estimateTokens(text), !supportsExactTokens(target.Agent.ID))
	return text, nil
}

// chatCommandArgs builds the headless command line. Autonomous args, which
// skip the agent's own permission prompts, are appended only when the user
// explicitly enabled autonomous mode for this run.
func chatCommandArgs(target *adapter.Adapter, prompt string, autonomous bool) []string {
	args := make([]string, 0, len(target.Agent.ChatArgs)+len(target.Agent.AutonomousArgs))
	for _, arg := range target.Agent.ChatArgs {
		args = append(args, strings.ReplaceAll(arg, "{prompt}", prompt))
	}
	if autonomous {
		args = append(args, target.Agent.AutonomousArgs...)
	}
	return args
}

func (s *Server) handleMaestro(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var body struct {
		Command string `json:"command"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	cmdText := strings.TrimSpace(body.Command)
	if cmdText == "" {
		http.Error(w, "comando vazio", http.StatusBadRequest)
		return
	}

	target := "all"
	payload := cmdText
	if strings.HasPrefix(cmdText, "@") {
		parts := strings.SplitN(cmdText[1:], " ", 2)
		target = strings.ToLower(strings.TrimSpace(parts[0]))
		if len(parts) > 1 {
			payload = strings.TrimSpace(parts[1])
		} else {
			payload = ""
		}
	}
	if payload == "" {
		http.Error(w, "informe a ordem após @"+target, http.StatusBadRequest)
		return
	}

	s.mu.RLock()
	var targets []string
	for id, sess := range s.sessions {
		if sess.status == "exited" {
			continue
		}
		if target == "all" || strings.Contains(strings.ToLower(sess.adapter.Agent.ID), target) || strings.Contains(strings.ToLower(id), target) {
			targets = append(targets, id)
		}
	}
	s.mu.RUnlock()

	if len(targets) == 0 {
		http.Error(w, fmt.Sprintf("nenhum agente ativo encontrado para @%s", target), http.StatusNotFound)
		return
	}

	for _, id := range targets {
		_ = s.injectPTY(id, payload+"\r")
	}
	writeJSON(w, http.StatusOK, map[string]any{"sent_to": targets})
}

func (s *Server) handleSessions(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		s.mu.RLock()
		out := make([]SessionView, 0, len(s.sessions))
		for _, sess := range s.sessions {
			out = append(out, sess.view())
		}
		s.mu.RUnlock()
		writeJSON(w, http.StatusOK, out)

	case http.MethodPost:
		var req struct {
			AgentID string `json:"agent_id"`
			Repo    string `json:"repo"`
			Workdir string `json:"workdir"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}
		wd := strings.Trim(req.Workdir, "\r\n")
		if wd != "" {
			st, err := os.Stat(wd)
			if err != nil {
				http.Error(w, fmt.Sprintf("erro ao acessar diretório %q: %v", wd, err), http.StatusBadRequest)
				return
			}
			if !st.IsDir() {
				http.Error(w, fmt.Sprintf("o caminho não é um diretório: %q", wd), http.StatusBadRequest)
				return
			}
		}
		sess, err := s.startSession(req.AgentID, req.Repo, wd)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		writeJSON(w, http.StatusCreated, sess.view())

	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleSessionAction(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/sessions/")
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) == 0 || parts[0] == "" {
		http.NotFound(w, r)
		return
	}
	id := parts[0]

	if len(parts) == 1 && r.Method == http.MethodDelete {
		s.mu.Lock()
		sess, ok := s.sessions[id]
		if ok {
			delete(s.sessions, id)
		}
		s.mu.Unlock()
		if !ok {
			http.NotFound(w, r)
			return
		}
		_ = sess.ptyFile.Close()
		if sess.cmd.Process != nil {
			_ = sess.cmd.Process.Kill()
		}
		s.broadcast("update")
		w.WriteHeader(http.StatusNoContent)
		return
	}

	if len(parts) == 2 && parts[1] == "resize" && r.Method == http.MethodPost {
		var body struct {
			Cols uint16 `json:"cols"`
			Rows uint16 `json:"rows"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}
		s.mu.RLock()
		sess, ok := s.sessions[id]
		s.mu.RUnlock()
		if !ok {
			http.NotFound(w, r)
			return
		}
		if body.Cols >= 20 && body.Rows >= 5 {
			_ = pty.Setsize(sess.ptyFile, &pty.Winsize{Cols: body.Cols, Rows: body.Rows})
		}
		w.WriteHeader(http.StatusNoContent)
		return
	}

	if len(parts) == 2 && parts[1] == "input" && r.Method == http.MethodPost {
		s.mu.RLock()
		sess, ok := s.sessions[id]
		s.mu.RUnlock()
		if !ok {
			http.NotFound(w, r)
			return
		}
		sess.mu.Lock()
		waiting := sess.status == "waiting_approval"
		sess.mu.Unlock()
		if waiting {
			http.Error(w, "aprovação pendente: use /approve", http.StatusConflict)
			return
		}
		var body struct {
			Data string `json:"data"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}
		if err := s.injectPTY(id, body.Data); err != nil {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		w.WriteHeader(http.StatusNoContent)
		return
	}

	if len(parts) == 2 && parts[1] == "approve" && r.Method == http.MethodPost {
		var body struct {
			ApprovalID string `json:"approval_id"`
			PromptHash string `json:"prompt_hash"`
			Input      string `json:"input"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}
		if err := s.resolver.Resolve(body.ApprovalID, body.PromptHash, body.Input); err != nil {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "approved"})
		return
	}

	if len(parts) == 2 && parts[1] == "stream" && r.Method == http.MethodGet {
		s.handleSessionStream(w, r, id)
		return
	}

	http.NotFound(w, r)
}

func (s *Server) handleSessionStream(w http.ResponseWriter, r *http.Request, id string) {
	s.mu.RLock()
	sess, ok := s.sessions[id]
	s.mu.RUnlock()
	if !ok {
		http.NotFound(w, r)
		return
	}

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	sess.mu.Lock()
	initial := append([]byte(nil), sess.rawBuf...)
	sess.mu.Unlock()
	if len(initial) > 0 {
		_, _ = fmt.Fprintf(w, "data: %s\n\n", base64.StdEncoding.EncodeToString(initial))
		flusher.Flush()
	}

	ch := make(chan string, 32)
	s.sseMu.Lock()
	s.sseClients[ch] = struct{}{}
	s.sseMu.Unlock()
	defer func() {
		s.sseMu.Lock()
		delete(s.sseClients, ch)
		s.sseMu.Unlock()
	}()

	for {
		select {
		case <-r.Context().Done():
			return
		case msg := <-ch:
			prefix := "pty:" + id + ":"
			if strings.HasPrefix(msg, prefix) {
				_, _ = fmt.Fprintf(w, "data: %s\n\n", strings.TrimPrefix(msg, prefix))
				flusher.Flush()
			}
		}
	}
}

func (s *Server) handleSSE(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	ch := make(chan string, 16)
	s.sseMu.Lock()
	s.sseClients[ch] = struct{}{}
	s.sseMu.Unlock()
	defer func() {
		s.sseMu.Lock()
		delete(s.sseClients, ch)
		s.sseMu.Unlock()
	}()

	_, _ = fmt.Fprintf(w, "data: connected\n\n")
	flusher.Flush()

	for {
		select {
		case <-r.Context().Done():
			return
		case msg := <-ch:
			_, _ = fmt.Fprintf(w, "data: %s\n\n", msg)
			flusher.Flush()
		}
	}
}

func (s *Server) startSession(agentID, repo, workdir string) (*managedSession, error) {
	adapters, err := s.loadAdapters()
	if err != nil {
		return nil, err
	}
	var target *adapter.Adapter
	for _, a := range adapters {
		if a.Agent.ID == agentID {
			target = a
			break
		}
	}
	if target == nil {
		return nil, fmt.Errorf("adapter %q not found", agentID)
	}
	if _, err := exec.LookPath(target.Agent.Binary); err != nil {
		return nil, fmt.Errorf("binary %q not found in PATH", target.Agent.Binary)
	}

	if workdir == "" {
		workdir, _ = os.Getwd()
	}
	if repo == "" {
		repo = filepath.Base(workdir)
	}
	id := fmt.Sprintf("ag-%s-%s-%d", repo, target.Agent.ID, time.Now().Unix()%10000)

	cmd := exec.Command(target.Agent.Binary, target.Agent.Args...)
	cmd.Dir = workdir
	cmd.Env = append(os.Environ(), "TERM=xterm-256color")
	ptmx, err := pty.StartWithSize(cmd, &pty.Winsize{Cols: 80, Rows: 20})
	if err != nil {
		return nil, err
	}

	sess := &managedSession{
		id:      id,
		adapter: target,
		repo:    repo,
		cmd:     cmd,
		ptyFile: ptmx,
		watcher: approval.NewWatcher(target),
		status:  "running",
	}

	s.mu.Lock()
	s.sessions[id] = sess
	s.mu.Unlock()

	s.saveHistory(HistoryEntry{
		AgentID:   target.Agent.ID,
		AgentName: target.Agent.Name,
		Repo:      repo,
		Workdir:   workdir,
		LastUsed:  time.Now(),
	})

	go s.readLoop(sess)
	s.broadcast("update")
	return sess, nil
}

var (
	ansiCSI = regexp.MustCompile(`\x1b\[[0-9;?]*[a-zA-Z]`)
	ansiOSC = regexp.MustCompile(`\x1b\][^\x07\x1b]*(?:\x07|\x1b\\)`)
	ansiEsc = regexp.MustCompile(`\x1b[()][A-Z0-9]|\x1b[a-zA-Z=<>]`)
)

func stripANSI(s string) string {
	s = ansiOSC.ReplaceAllString(s, "")
	s = ansiCSI.ReplaceAllString(s, "")
	s = ansiEsc.ReplaceAllString(s, "")
	return s
}

func (s *Server) readLoop(sess *managedSession) {
	buf := make([]byte, 4096)
	for {
		n, err := sess.ptyFile.Read(buf)
		if n > 0 {
			raw := string(buf[:n])
			clean := stripANSI(raw)
			sess.mu.Lock()
			sess.rawBuf = append(sess.rawBuf, buf[:n]...)
			if len(sess.rawBuf) > 65536 {
				sess.rawBuf = sess.rawBuf[len(sess.rawBuf)-65536:]
			}
			for _, line := range strings.Split(clean, "\n") {
				line = strings.TrimRight(line, "\r ")
				if line != "" {
					sess.lines = append(sess.lines, line)
				}
			}
			if len(sess.lines) > 40 {
				sess.lines = sess.lines[len(sess.lines)-40:]
			}
			if req, ok, _ := sess.watcher.Check(sess.id, clean, time.Now()); ok {
				sess.status = "waiting_approval"
				sess.pendingReq = req
				s.resolver.Register(req)
			}
			sess.mu.Unlock()
			s.broadcast("pty:" + sess.id + ":" + base64.StdEncoding.EncodeToString(buf[:n]))
			s.broadcast("update")
		}
		if err != nil {
			sess.mu.Lock()
			sess.status = "exited"
			sess.mu.Unlock()
			s.broadcast("pty:" + sess.id + ":" + base64.StdEncoding.EncodeToString(buf[:n]))
			s.broadcast("update")
			return
		}
	}
}

func (ms *managedSession) view() SessionView {
	ms.mu.Lock()
	defer ms.mu.Unlock()
	v := SessionView{
		ID:        ms.id,
		AgentID:   ms.adapter.Agent.ID,
		AgentName: ms.adapter.Agent.Name,
		Repo:      ms.repo,
		Status:    ms.status,
		Output:    strings.Join(ms.lines, "\n"),
	}
	if ms.pendingReq != nil {
		v.ApprovalID = ms.pendingReq.ID
		v.PromptHash = ms.pendingReq.PromptHash
		v.PromptText = ms.pendingReq.Prompt
	}
	return v
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
