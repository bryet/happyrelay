package protocol

import (
	"net"
	"net/netip"
	"strconv"
	"strings"
)

// NormalizePublicAddr validates a per-instance dial address on both sides of the control channel.
// An empty host keeps the observed peer IP. An invalid address is never used for dialing.
func NormalizePublicAddr(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" || len(raw) > 265 {
		return ""
	}
	host, port, err := net.SplitHostPort(raw)
	if err != nil || len(port) > 5 || strings.HasPrefix(port, "+") {
		return ""
	}
	n, err := strconv.Atoi(port)
	if err != nil || n < 1 || n > 65535 {
		return ""
	}
	if strings.HasPrefix(raw, "[") {
		ip, err := netip.ParseAddr(host)
		if err != nil || !ip.Is6() || ip.Zone() != "" {
			return ""
		}
		host = ip.String()
	} else {
		for _, r := range host {
			if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || strings.ContainsRune("._-", r)) {
				return ""
			}
		}
	}
	return net.JoinHostPort(host, strconv.Itoa(n))
}
