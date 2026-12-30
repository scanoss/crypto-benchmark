The only cryptographic use I found in the dependencies is a SHA-256 call in `libb`, and the application never reaches it.

- **Entry point:** `app/main.go` registers one route, `/health`, which only returns "ok". The `fingerprint` handler calls `liba.Fingerprint`, which calls `libb.Digest`. That handler is never registered with the router, so no call path from `main` gets there. The in-process request to `/fingerprint` just returns a 404.
- **The use:** `libb/libb.go` line 6 calls `sha256.Sum256(data)`. I marked it unreachable.
- **Third-party dependencies:** I did not audit gin or its transitive dependencies, such as `golang.org/x/crypto` and `quic-go`. They aren't in the project directory. Reading the module cache was blocked, and so was running shell commands. Any cryptography in them is therefore missing from this answer, and so is any reachability verdict for it. To cover them, I'd need read access to the Go module cache, for example through `/add-dir`.

```json
{"claims": [{"component": "example.com/cbench/handler-gin/libb", "file": "libb.go", "lines": [6, 6], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"}]}
```