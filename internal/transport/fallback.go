package transport

import (
	"fmt"
	"os/exec"
)

// LookPathFunc abstracts exec.LookPath for testing.
type LookPathFunc func(string) (string, error)

// SelectTransport chooses the first available transport from the fallback chain
// based on installed binaries and probe results.
func SelectTransport(chain []string, probe ProbeResult, lookPath LookPathFunc) (string, error) {
	if lookPath == nil {
		lookPath = exec.LookPath
	}

	for _, t := range chain {
		switch t {
		case "mosh+tmux":
			if !probe.UDPReachable {
				continue
			}
			if _, err := lookPath("mosh"); err == nil {
				return t, nil
			}
		case "et+tmux":
			if !probe.TCPReachable {
				continue
			}
			if _, err := lookPath("et"); err == nil {
				return t, nil
			}
		case "ssh+tmux", "ssh-only":
			if !probe.TCPReachable {
				continue
			}
			if _, err := lookPath("ssh"); err == nil {
				return t, nil
			}
		}
	}

	return "", fmt.Errorf("no viable transport found in chain %v", chain)
}
