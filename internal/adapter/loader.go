package adapter

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/BurntSushi/toml"
)

// LoadFile reads, parses, and validates a single TOML adapter file.
func LoadFile(path string) (*Adapter, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read adapter %s: %w", path, err)
	}

	var a Adapter
	if err := toml.Unmarshal(data, &a); err != nil {
		return nil, fmt.Errorf("parse adapter %s: %w", path, err)
	}

	if err := validate(&a); err != nil {
		return nil, fmt.Errorf("validate adapter %s: %w", path, err)
	}

	return &a, nil
}

// LoadDir loads all .toml adapter files from the given directory.
func LoadDir(dir string) ([]*Adapter, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("read adapters dir %s: %w", dir, err)
	}

	var adapters []*Adapter
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".toml") {
			continue
		}
		a, err := LoadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			return nil, err
		}
		adapters = append(adapters, a)
	}
	return adapters, nil
}

// LoadFS loads all .toml adapter files from an fs.FS.
func LoadFS(fsys fs.FS) ([]*Adapter, error) {
	entries, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return nil, fmt.Errorf("read adapters fs: %w", err)
	}
	var adapters []*Adapter
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".toml") {
			continue
		}
		data, err := fs.ReadFile(fsys, entry.Name())
		if err != nil {
			return nil, fmt.Errorf("read adapter %s: %w", entry.Name(), err)
		}
		var a Adapter
		if _, err := toml.Decode(string(data), &a); err != nil {
			return nil, fmt.Errorf("parse adapter %s: %w", entry.Name(), err)
		}
		if err := validate(&a); err != nil {
			return nil, fmt.Errorf("validate adapter %s: %w", entry.Name(), err)
		}
		adapters = append(adapters, &a)
	}
	return adapters, nil
}

func validate(a *Adapter) error {
	if a.SchemaVersion != 1 {
		return fmt.Errorf("unsupported schema_version %d (expected 1)", a.SchemaVersion)
	}
	if strings.TrimSpace(a.Agent.ID) == "" {
		return fmt.Errorf("agent.id is required")
	}
	if strings.TrimSpace(a.Agent.Binary) == "" {
		return fmt.Errorf("agent.binary is required")
	}
	for _, p := range a.Detection.PromptPatterns {
		if _, err := regexp.Compile(p); err != nil {
			return fmt.Errorf("invalid prompt_pattern %q: %w", p, err)
		}
	}
	for _, p := range a.Detection.ErrorPatterns {
		if _, err := regexp.Compile(p); err != nil {
			return fmt.Errorf("invalid error_pattern %q: %w", p, err)
		}
	}
	return nil
}
