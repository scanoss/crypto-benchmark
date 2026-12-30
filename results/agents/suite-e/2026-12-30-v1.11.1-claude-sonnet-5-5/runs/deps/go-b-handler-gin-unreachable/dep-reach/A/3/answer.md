The only cryptographic use I found in the dependencies is a SHA-256 call in `libb`, and the application never reaches it.

- **Entry point:** `main` in `app/main.go` registers one route, `/health`. The `fingerprint` handler is defined but never registered with the router. The in-process request to `/fingerprint?data=hello` therefore gets a 404.
- **Call chain:** `fingerprint` calls `liba.Fingerprint`, which calls `libb.Digest`, which calls `sha256.Sum256` at `libb/libb.go` line 6. Nothing reachable from `main` starts that chain, so I marked it unreachable.
- **Not checked:** the other transitive dependencies in `go.mod` (gin, quic-go, `golang.org/x/crypto`, and others) aren't in the project directory. I couldn't read the Go module cache because it's outside the allowed working directories. I also couldn't run shell commands. I report no uses from those packages, because I didn't see any through a tool. That doesn't show they contain none, and it doesn't show which of their uses the application reaches.

```json
{"claims": [{"component": "example.com/cbench/handler-gin/libb", "file": "libb.go", "lines": [6, 6], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"}]}
```