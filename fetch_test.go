package main

import (
	"strings"
	"testing"
)

func TestReadLimited(t *testing.T) {
	tests := []struct {
		name          string
		input         string
		limit         int64
		wantBody      string
		wantTruncated bool
	}{
		{"shorter than limit", "abc", 5, "abc", false},
		{"exactly the limit", "abcde", 5, "abcde", false},
		{"longer than limit", "abcdefgh", 5, "abcde", true},
		{"empty input", "", 5, "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body, truncated, err := readLimited(strings.NewReader(tt.input), tt.limit)
			if err != nil {
				t.Fatalf("readLimited() error: %v", err)
			}
			if string(body) != tt.wantBody {
				t.Errorf("body = %q; want %q", body, tt.wantBody)
			}
			if truncated != tt.wantTruncated {
				t.Errorf("truncated = %t; want %t", truncated, tt.wantTruncated)
			}
		})
	}
}
