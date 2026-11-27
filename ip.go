package main

import "net"

var blockedNets = mustParseCIDRs(
	"100.64.0.0/10",
	"198.18.0.0/15",
)

func mustParseCIDRs(cidrs ...string) []*net.IPNet {
	var nets []*net.IPNet

	for _, cidr := range cidrs {
		_, network, err := net.ParseCIDR(cidr)
		if err != nil {
			panic(err)
		}
		nets = append(nets, network)
	}

	return nets
}

// isAllowedIP reports whether connecting to ip is permitted.
func isAllowedIP(ip net.IP) bool {
	if ip == nil || ip.To16() == nil {
		return false
	}

	for _, network := range blockedNets {
		if network.Contains(ip) {
			return false
		}
	}

	return !ip.IsLoopback() &&
		!ip.IsPrivate() &&
		!ip.IsLinkLocalUnicast() &&
		!ip.IsLinkLocalMulticast() &&
		!ip.IsUnspecified() &&
		!ip.IsMulticast()
}
