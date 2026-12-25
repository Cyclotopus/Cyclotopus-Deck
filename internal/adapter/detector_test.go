package adapter

import (
	"errors"
	"testing"
)

func TestDetectWithLookPath(t *testing.T) {
	adapters := []*Adapter{
		{Agent: AgentConfig{ID: "claude-code", Binary: "claude"}},
		{Agent: AgentConfig{ID: "codex", Binary: "codex"}},
	}

	fakeLookPath := func(bin string) (string, error) {
		if bin == "claude" {
			return "/usr/local/bin/claude", nil
		}
		return "", errors.New("not found")
	}

	results := DetectWithLookPath(adapters, fakeLookPath)
	if len(results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(results))
	}
	if !results[0].Installed || results[0].BinaryPath != "/usr/local/bin/claude" {
		t.Errorf("expected claude-code to be installed at /usr/local/bin/claude, got %+v", results[0])
	}
	if results[1].Installed {
		t.Errorf("expected codex to not be installed, got %+v", results[1])
	}
}

func TestMatchPromptAndError(t *testing.T) {
	a := &Adapter{
		Detection: DetectionConfig{
			PromptPatterns: []string{
				`(?i)do you want to proceed\?`,
				`(?i)\[y/n\]`,
			},
			ErrorPatterns: []string{
				`(?i)rate limit`,
			},
		},
	}

	if !MatchPrompt(a, "Do you want to proceed? [y/n]") {
		t.Error("expected prompt to match")
	}
	if MatchPrompt(a, "Compiling project...") {
		t.Error("did not expect normal output to match prompt")
	}
	if !MatchError(a, "API Error: Rate limit exceeded") {
		t.Error("expected error to match")
	}
	if MatchError(a, "All tests passed") {
		t.Error("did not expect success output to match error")
	}
}
