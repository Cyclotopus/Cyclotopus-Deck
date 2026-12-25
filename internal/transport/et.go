package transport

import "os/exec"

// BuildETCommand constructs an Eternal Terminal (et) command for a host and remote command.
func BuildETCommand(host SSHHost, remoteCmd string) *exec.Cmd {
	target := host.HostName
	if target == "" {
		target = host.Alias
	}
	if host.User != "" {
		target = host.User + "@" + target
	}

	args := []string{target}
	if remoteCmd != "" {
		args = append(args, "-c", remoteCmd)
	}
	return exec.Command("et", args...)
}
