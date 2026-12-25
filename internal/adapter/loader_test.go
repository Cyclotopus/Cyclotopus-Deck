package adapter

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadFile_Valid(t *testing.T) {
	a, err := LoadFile(filepath.Join("..", "..", "adapters", "claude-code.toml"))
	if err != nil {
		t.Fatalf("LoadFile failed: %v", err)
	}
	if a.SchemaVersion != 1 {
		t.Errorf("expected schema_version 1, got %d", a.SchemaVersion)
	}
	if a.Agent.ID != "claude-code" {
		t.Errorf("expected agent.id claude-code, got %q", a.Agent.ID)
	}
	if a.Agent.Binary != "claude" {
		t.Errorf("expected agent.binary claude, got %q", a.Agent.Binary)
	}
	if a.Session.NamingPattern != "ag-{repo}-{agent}" {
		t.Errorf("expected naming_pattern ag-{repo}-{agent}, got %q", a.Session.NamingPattern)
	}
	if len(a.Detection.PromptPatterns) == 0 {
		t.Error("expected non-empty prompt_patterns")
	}
}

func TestLoadDir(t *testing.T) {
	adapters, err := LoadDir(filepath.Join("..", "..", "adapters"))
	if err != nil {
		t.Fatalf("LoadDir failed: %v", err)
	}
	if len(adapters) != 16 {
		t.Fatalf("expected 16 adapters, got %d", len(adapters))
	}
}

func TestLoadFile_InvalidSchemaVersion(t *testing.T) {
	tmp := t.TempDir()
	path := filepath.Join(tmp, "bad.toml")
	content := `
schema_version = 99
[agent]
id = "test"
binary = "test"
`
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadFile(path); err == nil {
		t.Fatal("expected error for unsupported schema_version, got nil")
	}
}

func TestLoadFile_InvalidRegex(t *testing.T) {
	tmp := t.TempDir()
	path := filepath.Join(tmp, "bad_regex.toml")
	content := `
schema_version = 1
[agent]
id = "test"
binary = "test"
[detection]
prompt_patterns = ["[unclosed"]
`
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadFile(path); err == nil {
		t.Fatal("expected error for invalid regex, got nil")
	}
}
