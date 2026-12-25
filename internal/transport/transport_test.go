package transport

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestParseSSHConfig(t *testing.T) {
	tmp := t.TempDir()
	cfgPath := filepath.Join(tmp, "config")
	content := `
Host gpu-box
  HostName 10.0.0.5
  User flavio
  Port 2222
  ProxyJump bastion
`
	if err := os.WriteFile(cfgPath, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	hosts, err := ParseSSHConfig(cfgPath)
	if err != nil {
		t.Fatalf("ParseSSHConfig failed: %v", err)
	}
	if len(hosts) != 1 {
		t.Fatalf("expected 1 host, got %d", len(hosts))
	}
	if hosts[0].Alias != "gpu-box" || hosts[0].HostName != "10.0.0.5" || hosts[0].ProxyJump != "bastion" || hosts[0].Port != "2222" {
		t.Errorf("unexpected host parsed: %+v", hosts[0])
	}
}

func TestSelectTransport_Fallback(t *testing.T) {
	chain := []string{"mosh+tmux", "et+tmux", "ssh+tmux"}
	lookPath := func(bin string) (string, error) {
		if bin == "ssh" || bin == "et" {
			return "/usr/bin/" + bin, nil
		}
		return "", errors.New("not found")
	}

	// UDP blocked, TCP open -> should skip mosh+tmux and pick et+tmux
	got, err := SelectTransport(chain, ProbeResult{UDPReachable: false, TCPReachable: true}, lookPath)
	if err != nil {
		t.Fatalf("SelectTransport failed: %v", err)
	}
	if got != "et+tmux" {
		t.Errorf("expected et+tmux, got %q", got)
	}
}
