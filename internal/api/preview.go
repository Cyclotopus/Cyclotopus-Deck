package api

import (
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// handlePreview lists HTML files in the project folder, or returns one
// file's content for the sandboxed iframe preview. Paths are confined to
// the project folder.
func (s *Server) handlePreview(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	dir := r.URL.Query().Get("dir")
	if dir == "" {
		http.Error(w, "informe a pasta do projeto", http.StatusBadRequest)
		return
	}
	if file := r.URL.Query().Get("file"); file != "" {
		clean := filepath.Clean(filepath.Join(dir, file))
		if !strings.HasPrefix(clean, filepath.Clean(dir)+string(os.PathSeparator)) {
			http.Error(w, "arquivo fora do projeto", http.StatusBadRequest)
			return
		}
		data, err := os.ReadFile(clean)
		if err != nil {
			http.Error(w, "arquivo não encontrado", http.StatusNotFound)
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"html": string(data)})
		return
	}
	files := []string{}
	_ = filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() && (d.Name() == ".git" || d.Name() == "node_modules") {
			return filepath.SkipDir
		}
		if !d.IsDir() && (strings.HasSuffix(strings.ToLower(d.Name()), ".html") || strings.HasSuffix(strings.ToLower(d.Name()), ".htm")) {
			if rel, err := filepath.Rel(dir, path); err == nil {
				files = append(files, rel)
			}
		}
		return nil
	})
	sort.Strings(files)
	writeJSON(w, http.StatusOK, map[string]any{"files": files})
}
