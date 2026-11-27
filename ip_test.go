package main

import (
	"net"
	"testing"
)

func TestIsAllowedIP(t *testing.T) {
	tests := []struct {
		name string
		ip   string
		want bool
	}{
		{"public IPv4", "8.8.8.8", true},
		{"loopback IPv4", "127.0.0.1", false},
		{"private 10/8", "10.0.0.5", false},
		{"private 192.168/16", "192.168.1.10", false},
		{"link-local IPv4", "169.254.169.254", false},
		{"unspecified IPv4", "0.0.0.0", false},
		{"loopback IPv6", "::1", false},
		{"unspecified IPv6", "::", false},
		{"invalid IP", "not-an-ip", false},
		{"multicast IPv4", "224.0.0.1", false},
		{"IPv4-mapped loopback", "::ffff:127.0.0.1", false},
		{"shared address space", "100.100.100.200", false},
		{"benchmarking range", "198.18.0.1", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isAllowedIP(net.ParseIP(tt.ip))
			if got != tt.want {
				t.Errorf("isAllowedIP(%q) = %t; want %t", tt.ip, got, tt.want)
			}
		})
	}
}
