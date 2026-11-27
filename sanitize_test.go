package main

import "testing"

func TestSanitizePreview(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"printable text", "Hello, 世界", "Hello, 世界"},
		{"ANSI escape", "\x1b[31mred\x1b[0m", "�[31mred�[0m"},
		{"newline", "first\nsecond", "first�second"},
		{"tab", "first\tsecond", "first�second"},
		{"carriage return", "status=500\rstatus=200", "status=500�status=200"},
		{"invisible format character", "ab\u202ecd", "ab�cd"},
		{"screen-clear escape", "\x1b[2Jboom", "�[2Jboom"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := sanitizePreview(tt.in)
			if got != tt.want {
				t.Errorf("sanitizePreview(%q) = %q; want %q", tt.in, got, tt.want)
			}
		})
	}
}
