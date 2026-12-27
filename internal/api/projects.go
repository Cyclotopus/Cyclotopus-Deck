package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Project is the unit of everything in the cockpit: folder, flow,
// conversations and history all belong to a project.
type Project struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Path      string    `json:"path"`
	Stack     string    `json:"stack,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	LastUsed  time.Time `json:"last_used"`
}

type projectsFile struct {
	Projects []Project `json:"projects"`
	ActiveID string    `json:"active_id"`
}

func projectsPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".agent-room", "projects.json")
}

func loadProjects() projectsFile {
	var pf projectsFile
	b, err := os.ReadFile(projectsPath())
	if err == nil {
		_ = json.Unmarshal(b, &pf)
	}
	if pf.Projects == nil {
		pf.Projects = []Project{}
	}
	return pf
}

func saveProjects(pf projectsFile) error {
	p := projectsPath()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(pf, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(p, b, 0o644)
}

func (s *Server) handleProjects(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, loadProjects())
	case http.MethodPost:
		var body struct {
			Name string `json:"name"`
			Path string `json:"path"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}
		path := strings.TrimSpace(body.Path)
		if path == "" {
			http.Error(w, "escolha a pasta do projeto", http.StatusBadRequest)
			return
		}
		st, err := os.Stat(path)
		if err != nil || !st.IsDir() {
			http.Error(w, fmt.Sprintf("a pasta %q não existe ou não é um diretório; confira o caminho e tente de novo", path), http.StatusBadRequest)
			return
		}
		name := strings.TrimSpace(body.Name)
		if name == "" {
			name = filepath.Base(path)
		}
		pf := loadProjects()
		now := time.Now()
		for i, p := range pf.Projects {
			if p.Path == path {
				pf.Projects[i].Name = name
				pf.Projects[i].LastUsed = now
				pf.ActiveID = p.ID
				if err := saveProjects(pf); err != nil {
					http.Error(w, err.Error(), http.StatusInternalServerError)
					return
				}
				writeJSON(w, http.StatusOK, pf)
				return
			}
		}
		proj := Project{
			Stack:     detectStack(path),
			ID:        fmt.Sprintf("proj-%d", now.UnixNano()),
			Name:      name,
			Path:      path,
			CreatedAt: now,
			LastUsed:  now,
		}
		pf.Projects = append([]Project{proj}, pf.Projects...)
		pf.ActiveID = proj.ID
		if err := saveProjects(pf); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, pf)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleProjectActive(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var body struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	pf := loadProjects()
	for i, p := range pf.Projects {
		if p.ID == body.ID {
			pf.Projects[i].LastUsed = time.Now()
			pf.ActiveID = p.ID
			if err := saveProjects(pf); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			writeJSON(w, http.StatusOK, pf)
			return
		}
	}
	http.Error(w, "projeto não encontrado; ele pode ter sido removido da lista", http.StatusNotFound)
}

// handleProjectDelete removes only the registry entry (and, client-side,
// its history). The folder on disk is never touched.
func (s *Server) handleProjectDelete(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var body struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	pf := loadProjects()
	kept := pf.Projects[:0]
	found := false
	for _, p := range pf.Projects {
		if p.ID == body.ID {
			found = true
			continue
		}
		kept = append(kept, p)
	}
	if !found {
		http.Error(w, "projeto não encontrado; ele pode já ter sido removido", http.StatusNotFound)
		return
	}
	pf.Projects = kept
	if pf.ActiveID == body.ID {
		pf.ActiveID = ""
	}
	if err := saveProjects(pf); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, pf)
}

// detectStack guesses the project stack from marker files in its root.
func detectStack(dir string) string {
	markers := []struct{ file, stack string }{
		{"go.mod", "Go"},
		{"package.json", "Node.js / TypeScript"},
		{"composer.json", "PHP"},
		{"pyproject.toml", "Python"},
		{"requirements.txt", "Python"},
		{"Cargo.toml", "Rust"},
		{"pom.xml", "Java"},
		{"build.gradle", "Java / Kotlin"},
		{"Gemfile", "Ruby"},
		{"mix.exs", "Elixir"},
	}
	for _, m := range markers {
		if _, err := os.Stat(filepath.Join(dir, m.file)); err == nil {
			return m.stack
		}
	}
	return ""
}

// stackForPath returns the registered stack for a project folder, if any.
func stackForPath(path string) string {
	for _, p := range loadProjects().Projects {
		if p.Path == path {
			return p.Stack
		}
	}
	return ""
}

func (s *Server) handleProjectStack(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var body struct {
		ID    string `json:"id"`
		Stack string `json:"stack"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	pf := loadProjects()
	for i, p := range pf.Projects {
		if p.ID == body.ID {
			pf.Projects[i].Stack = strings.TrimSpace(body.Stack)
			if err := saveProjects(pf); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			writeJSON(w, http.StatusOK, pf)
			return
		}
	}
	http.Error(w, "projeto não encontrado; ele pode ter sido removido da lista", http.StatusNotFound)
}
