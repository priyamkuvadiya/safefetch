package main

import (
	"strings"
	"testing"
)

func TestValidateURL(t *testing.T) {
	tests := []struct {
		name       string
		input      string
		wantScheme string
		wantHost   string
		wantErr    string
	}{
		{
			name:       "valid HTTPS URL",
			input:      "https://api.boot.dev/v1/x",
			wantScheme: "https",
			wantHost:   "api.boot.dev",
		},
		{
			name:       "uppercase scheme",
			input:      "HTTPS://api.boot.dev/v1/x",
			wantScheme: "https",
			wantHost:   "api.boot.dev",
		},
		{
			name:    "HTTP is rejected",
			input:   "http://example.com",
			wantErr: "scheme",
		},
		{
			name:    "file URL is rejected",
			input:   "file:///etc/passwd",
			wantErr: "scheme",
		},
		{
			name:    "missing scheme",
			input:   "api.boot.dev/v1",
			wantErr: "scheme",
		},
		{
			name:    "missing host",
			input:   "https:///nohost",
			wantErr: "host",
		},
		{
			name:    "missing hostname with port",
			input:   "https://:443/x",
			wantErr: "host",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			u, err := validateURL(tt.input)

			if tt.wantErr != "" {
				if err == nil {
					t.Fatalf("validateURL(%q) error = nil; want an error containing %q", tt.input, tt.wantErr)
				}
				if !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("validateURL(%q) error = %q; want it to contain %q", tt.input, err, tt.wantErr)
				}
				return
			}

			if err != nil {
				t.Fatalf("validateURL(%q) unexpected error: %v", tt.input, err)
			}
			if u.Scheme != tt.wantScheme {
				t.Errorf("scheme = %q; want %q", u.Scheme, tt.wantScheme)
			}
			if u.Host != tt.wantHost {
				t.Errorf("host = %q; want %q", u.Host, tt.wantHost)
			}
		})
	}
}
