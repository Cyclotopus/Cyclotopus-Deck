package transport

import "os/exec"

// BuildMoshCommand constructs the mosh command arguments for a host and remote command.
func BuildMoshCommand(host SSHHost, remoteCmd string) *exec.Cmd {
	target := host.HostName
	if target == "" {
		target = host.Alias
	}
	if host.User != "" {
		target = host.User + "@" + target
	}

	args := []string{}
	if host.ProxyJump != "" {
		args = append(args, "--ssh=ssh -J "+host.ProxyJump)
	}
	args = append(args, target)
	if remoteCmd != "" {
		args = append(args, "--", remoteCmd)
	}
	return exec.Command("mosh", args...)
}
