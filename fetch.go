package main

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

const maxBody = 1 << 20

// readLimited reads up to limit bytes from r.
// truncated is true if r had more than limit bytes.
func readLimited(r io.Reader, limit int64) (body []byte, truncated bool, err error) {
	body, err = io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil {
		return nil, false, err
	}

	if int64(len(body)) > limit {
		return body[:int(limit)], true, nil
	}
	return body, false, nil
}

// fetch performs the request and returns status code, capped body,
// whether the body was truncated, and elapsed time.
func fetch(client *http.Client, u *url.URL) (int, []byte, bool, time.Duration, error) {
	start := time.Now()

	res, err := client.Get(u.String())
	if err != nil {
		return 0, nil, false, time.Since(start), err
	}
	defer res.Body.Close()

	body, truncated, err := readLimited(res.Body, maxBody)
	if err != nil {
		return res.StatusCode, nil, false, time.Since(start),
			fmt.Errorf("reading body: %w", err)
	}

	return res.StatusCode, body, truncated, time.Since(start), nil
}
