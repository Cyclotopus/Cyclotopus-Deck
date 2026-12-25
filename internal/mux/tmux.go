package mux

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

const SessionPrefix = "ag-"

// SessionName builds the standard tmux session name: ag-{repo}-{agent}.
func SessionName(repo, agent string) string {
	return fmt.Sprintf("%s%s-%s", SessionPrefix, sanitize(repo), sanitize(agent))
}

func sanitize(s string) string {
	s = strings.TrimSpace(s)
	s = strings.ReplaceAll(s, " ", "-")
	s = strings.ReplaceAll(s, ":", "-")
	s = strings.ReplaceAll(s, ".", "-")
	return s
}

// CreateSession starts a new detached tmux session named ag-{repo}-{agent}.
func CreateSession(repo, agent, workdir, command string) (string, error) {
	name := SessionName(repo, agent)
	args := []string{"new-session", "-d", "-s", name}
	if workdir != "" {
		args = append(args, "-c", workdir)
	}
	if command != "" {
		args = append(args, command)
	}

	cmd := exec.Command("tmux", args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("tmux new-session %s: %w (%s)", name, err, strings.TrimSpace(stderr.String()))
	}

	// Configure sober top tab bar with mouse support for this session.
	opts := [][]string{
		{"set-option", "-t", name, "mouse", "on"},
		{"set-option", "-t", name, "status-position", "top"},
		{"set-option", "-t", name, "status-style", "bg=colour235,fg=colour250"},
		{"set-option", "-t", name, "status-left", " FDE COCKPIT | "},
		{"set-option", "-t", name, "status-left-length", "20"},
		{"set-option", "-t", name, "status-right", " Ctrl+B D: Menu | Ctrl+B S: Sessões "},
		{"set-option", "-t", name, "status-right-length", "45"},
	}
	for _, o := range opts {
		_ = exec.Command("tmux", o...).Run()
	}

	return name, nil
}

// ListSessions returns all live tmux session names with the "ag-" prefix.
// If tmux is not running (no server), it returns an empty slice and nil error.
func ListSessions() ([]string, error) {
	cmd := exec.Command("tmux", "list-sessions", "-F", "#{session_name}")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		errMsg := stderr.String()
		if strings.Contains(errMsg, "no server running") ||
			strings.Contains(errMsg, "no current client") ||
			strings.Contains(errMsg, "No such file or directory") {
			return nil, nil
		}
		return nil, fmt.Errorf("tmux list-sessions: %w (%s)", err, strings.TrimSpace(errMsg))
	}

	var sessions []string
	for _, line := range strings.Split(stdout.String(), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, SessionPrefix) {
			sessions = append(sessions, line)
		}
	}
	return sessions, nil
}

// AttachSession attaches the current terminal to an existing tmux session.
func AttachSession(name string) error {
	cmd := exec.Command("tmux", "attach-session", "-t", name)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("tmux attach-session %s: %w", name, err)
	}
	return nil
}

// KillSession terminates an existing tmux session.
func KillSession(name string) error {
	cmd := exec.Command("tmux", "kill-session", "-t", name)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("tmux kill-session %s: %w (%s)", name, err, strings.TrimSpace(stderr.String()))
	}
	return nil
}
