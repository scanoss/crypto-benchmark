I found one cryptographic use in the dependencies that I could inspect, and it is unreachable from the entry point.

- **The use:** `libb/libb.go` line 6 calls `sha256.Sum256(data)` inside `Digest`. `liba.Fingerprint` calls `Digest`.
- **Why it is unreachable:** The only caller of `liba.Fingerprint` is the `fingerprint` handler in `app/main.go`. `main` never registers that handler. It registers only `/health`. So no call path from `main` reaches the hash. The in-process request to `/fingerprint?data=hello` therefore gets a 404.
- **What I could not check:** Only the project tree was readable, and the Go module cache was outside the allowed directories. I did not inspect the third-party modules in `go.mod`: gin, `golang.org/x/crypto`, quic-go, the mongo driver and others. Any cryptography in them is not in the list below.

```json
{"claims": [{"component": "example.com/cbench/handler-gin/libb", "file": "libb.go", "lines": [6, 6], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"}]}
```