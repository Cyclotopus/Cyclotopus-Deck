package adapter

import (
	"os/exec"
	"regexp"
)

// DetectResult holds the PATH availability check for an adapter's binary.
type DetectResult struct {
	Adapter    *Adapter
	Installed  bool
	BinaryPath string
}

// LookPathFunc abstracts exec.LookPath for testing.
type LookPathFunc func(file string) (string, error)

// Detect checks which adapters have their binary installed in PATH.
func Detect(adapters []*Adapter) []DetectResult {
	return DetectWithLookPath(adapters, exec.LookPath)
}

// DetectWithLookPath checks adapter binary availability using a custom lookup function.
func DetectWithLookPath(adapters []*Adapter, lookPath LookPathFunc) []DetectResult {
	results := make([]DetectResult, 0, len(adapters))
	for _, a := range adapters {
		path, err := lookPath(a.Agent.Binary)
		results = append(results, DetectResult{
			Adapter:    a,
			Installed:  err == nil && path != "",
			BinaryPath: path,
		})
	}
	return results
}

// MatchPrompt reports whether text matches any of the adapter's prompt_patterns.
func MatchPrompt(a *Adapter, text string) bool {
	return matchAny(a.Detection.PromptPatterns, text)
}

// MatchError reports whether text matches any of the adapter's error_patterns.
func MatchError(a *Adapter, text string) bool {
	return matchAny(a.Detection.ErrorPatterns, text)
}

func matchAny(patterns []string, text string) bool {
	for _, p := range patterns {
		re, err := regexp.Compile(p)
		if err != nil {
			continue
		}
		if re.MatchString(text) {
			return true
		}
	}
	return false
}
