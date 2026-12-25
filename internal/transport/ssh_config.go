package transport

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
)

// SSHHost represents a parsed host entry from ~/.ssh/config.
type SSHHost struct {
	Alias        string
	HostName     string
	User         string
	Port         string
	ProxyJump    string
	IdentityFile string
}

// ParseSSHConfig reads ~/.ssh/config (or a custom path) and returns host entries.
func ParseSSHConfig(path string) ([]SSHHost, error) {
	if path == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, err
		}
		path = filepath.Join(home, ".ssh", "config")
	}

	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var hosts []SSHHost
	var current *SSHHost

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}

		key := strings.ToLower(fields[0])
		val := strings.Join(fields[1:], " ")

		if key == "host" {
			if current != nil {
				hosts = append(hosts, *current)
			}
			current = &SSHHost{Alias: fields[1], Port: "22"}
			continue
		}

		if current == nil {
			continue
		}

		switch key {
		case "hostname":
			current.HostName = val
		case "user":
			current.User = val
		case "port":
			current.Port = val
		case "proxyjump":
			current.ProxyJump = val
		case "identityfile":
			current.IdentityFile = val
		}
	}

	if current != nil {
		hosts = append(hosts, *current)
	}

	return hosts, scanner.Err()
}
