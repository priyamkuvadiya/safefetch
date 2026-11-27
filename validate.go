package main

import (
	"fmt"
	"net/url"
)

func validateURL(raw string) (*url.URL, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("invalid URL: %w", err)
	}

	if u.Scheme != "https" {
		return nil, fmt.Errorf("scheme %q is not allowed", u.Scheme)
	}

	if u.Hostname() == "" {
		return nil, fmt.Errorf("host is required")
	}

	return u, nil

}
