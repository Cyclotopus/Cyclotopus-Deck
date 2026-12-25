package transport

import (
	"net"
	"time"
)

// ProbeResult describes network reachability for transport selection.
type ProbeResult struct {
	UDPReachable bool
	TCPReachable bool
}

// Probe tests TCP reachability (SSH/ET) and UDP reachability (Mosh) within timeout.
func Probe(host string, tcpPort string, udpPort string, timeout time.Duration) ProbeResult {
	if tcpPort == "" {
		tcpPort = "22"
	}
	if udpPort == "" {
		udpPort = "60001"
	}
	if timeout <= 0 {
		timeout = 1200 * time.Millisecond
	}

	res := ProbeResult{}

	if conn, err := net.DialTimeout("tcp", net.JoinHostPort(host, tcpPort), timeout); err == nil {
		res.TCPReachable = true
		_ = conn.Close()
	}

	// UDP dial succeeds locally if route exists; we check socket creation + deadline.
	if conn, err := net.DialTimeout("udp", net.JoinHostPort(host, udpPort), timeout); err == nil {
		res.UDPReachable = true
		_ = conn.Close()
	}

	return res
}
