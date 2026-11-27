# safefetch

A small Go CLI that fetches one user-supplied URL **safely**: the kind of check a server needs before fetching a "paste your webhook URL" link. Standard library only.

## Install

```bash
go install github.com/priyamkuvadiya/safefetch@latest
```

## Usage

```bash
$ safefetch https://api.boot.dev/v1/courses_rest_api/learn-http/issues
status=200 bytes=1312 time=391.782455ms
[{"estimate":19,"id":"0194fdc2-...","status":"TODO","title":"Fix that one bug nobody understands"},...

$ safefetch https://api.boot.dev/v1/does-not-exist
status=404 bytes=19 time=432.237869ms
404 page not found

$ safefetch https://localhost:8080/admin
rejected: Get "https://localhost:8080/admin": dial tcp 127.0.0.1:8080: IP 127.0.0.1: destination IP is not allowed
```

## Exit codes

| Code | Meaning |
| --- | --- |
| `0` | Got a response (any HTTP status, including 404 and 500) |
| `1` | No response: DNS failure, timeout, connection refused, read error |
| `2` | Rejected: bad URL, non-`https` scheme, missing host, or disallowed destination IP |

## What it protects against

- **SSRF:** only `https` URLs with a real hostname are accepted. Connections to loopback, private, link-local (including the cloud metadata address `169.254.169.254`), unspecified, multicast, shared address space (`100.64.0.0/10`) and benchmarking (`198.18.0.0/15`) IPs are refused.
- **DNS rebinding:** the IP is checked **at connect time** inside a custom `net.Dialer`, not in a separate lookup beforehand, so a domain can't pass the check with one IP and then connect to another. This also covers redirects. See ADR-006 in the design notes.
- **Hanging servers:** 10-second request timeout, 5-second connect timeout.
- **Huge bodies:** reads at most 1 MB and prints `truncated=true` if the body was larger.
- **Terminal tricks:** non-printable characters in the preview (escape sequences, `\r`, newlines, bidi overrides) are replaced with `�` before printing, so a response can't rewrite your screen or fake output lines.

## Development

```bash
go test ./...
go vet ./...
```
