package main

import (
	"strings"
	"unicode"
)

// sanitizePreview replaces non-printable characters so s is safe to print to a terminal. \n to prevent log injection attacks and \t to maintain consistency with other whitespace characters
func sanitizePreview(s string) string {
	return strings.Map(func(r rune) rune {
		if !unicode.IsPrint(r) {
			return unicode.ReplacementChar
		}
		return r
	}, s)
}
