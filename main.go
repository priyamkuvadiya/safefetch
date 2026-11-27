package main

import (
	"errors"
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "rejected: missing URL")
		os.Exit(2)
	}

	u, err := validateURL(os.Args[1])
	if err != nil {
		fmt.Fprintf(os.Stderr, "rejected: %v\n", err)
		os.Exit(2)
	}

	client := newSafeClient()

	status, body, truncated, elapsed, err := fetch(client, u)
	if err != nil {
		if errors.Is(err, errDisallowedIP) {
			fmt.Fprintf(os.Stderr, "rejected: %v\n", err)
			os.Exit(2)
		}
		fmt.Fprintf(os.Stderr, "fetch error: %v\n", err)
		os.Exit(1)
	}

	line := fmt.Sprintf("status=%d bytes=%d time=%s", status, len(body), elapsed)
	if truncated {
		line += " truncated=true"
	}
	fmt.Println(line)

	preview := []rune(string(body))
	previewCut := len(preview) > 200 || truncated
	if len(preview) > 200 {
		preview = preview[:200]
	}
	previewText := sanitizePreview(string(preview))
	if previewCut {
		previewText += "..."
	}
	fmt.Println(previewText)
}
