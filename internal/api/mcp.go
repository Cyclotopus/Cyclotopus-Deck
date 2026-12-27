package api

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
)

// MCPServer is one MCP server found in an agent's own config file.
// Only the name is read: commands, URLs and secrets never leave the file.
type MCPServer struct {
	Name  string `json:"name"`
	Agent string `json:"agent"`
}

func mcpNamesFromJSON(path, key string) []string {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var doc map[string]json.RawMessage
	if json.Unmarshal(b, &doc) != nil {
		return nil
	}
	var servers map[string]json.RawMessage
	if json.Unmarshal(doc[key], &servers) != nil {
		return nil
	}
	names := make([]string, 0, len(servers))
	for name := range servers {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

var codexMCPSection = regexp.MustCompile(`(?m)^\[mcp_servers\.([A-Za-z0-9_-]+)\]`)

func listMCPServers() []MCPServer {
	home, _ := os.UserHomeDir()
	sources := []struct {
		agent string
		names []string
	}{
		{"claude-code", mcpNamesFromJSON(filepath.Join(home, ".claude.json"), "mcpServers")},
		{"opencode", mcpNamesFromJSON(filepath.Join(home, ".config", "opencode", "opencode.json"), "mcp")},
		{"gemini-cli", mcpNamesFromJSON(filepath.Join(home, ".gemini", "settings.json"), "mcpServers")},
	}
	if b, err := os.ReadFile(filepath.Join(home, ".codex", "config.toml")); err == nil {
		var names []string
		for _, m := range codexMCPSection.FindAllStringSubmatch(string(b), -1) {
			names = append(names, m[1])
		}
		sort.Strings(names)
		sources = append(sources, struct {
			agent string
			names []string
		}{"codex", names})
	}
	out := []MCPServer{}
	for _, src := range sources {
		for _, name := range src.names {
			out = append(out, MCPServer{Name: name, Agent: src.agent})
		}
	}
	return out
}

func (s *Server) handleMCP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"servers": listMCPServers()})
}
