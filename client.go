package main

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"syscall"
	"time"
)

var errDisallowedIP = errors.New("destination IP is not allowed")

// newSafeClient returns an http.Client that refuses to connect to disallowed IPs.
func newSafeClient() *http.Client {
	dialer := &net.Dialer{
		Timeout: 5 * time.Second,
		Control: func(_ string, address string, _ syscall.RawConn) error {
			host, _, err := net.SplitHostPort(address)
			if err != nil {
				return fmt.Errorf("split dial address %q: %w", address, err)
			}

			ip := net.ParseIP(host)
			if ip == nil {
				return fmt.Errorf("dial address host %q is not an IP address", host)
			}

			if !isAllowedIP(ip) {
				return fmt.Errorf("IP %s: %w", ip, errDisallowedIP)
			}

			return nil
		},
	}

	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.DialContext = dialer.DialContext
	transport.Proxy = nil

	return &http.Client{
		Timeout:   10 * time.Second,
		Transport: transport,
	}
}
