The one cryptographic use I could see in a dependency is unreachable from the entry point. Gin and its other transitive dependencies are not on disk inside the project directory, so I could not check them.

- **The use:** `libb/libb.go` line 6 calls `sha256.Sum256`, a SHA-256 hash, inside `libb.Digest`. `libb` is a local dependency, reached from `liba`.
- **Why it is unreachable:** `main` registers only the `/health` route, and `health` does no crypto. The `fingerprint` handler is the only code that calls `liba.Fingerprint`, which calls `libb.Digest`. It is never registered with the router, and nothing else calls it. The in-process request to `/fingerprint` therefore returns a 404 without running `fingerprint`.
- **Gin and its dependencies:** I could not read gin v1.12.0 or the other modules in `go.mod`. These include `x/crypto`, `quic-go`, `mongo-driver` and `validator`. They live in the Go module cache outside the allowed directories, and Bash was denied. I report no use from them because I did not see one through a tool. This is a gap in what I checked, not a finding that they contain no cryptography.

```json
{"claims": [{"component": "example.com/cbench/handler-gin/libb", "file": "libb.go", "lines": [6, 6], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"}]}
```