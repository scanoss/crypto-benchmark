I found one cryptographic use in the dependencies that the project's sources show. Gin and its other dependencies aren't installed here (no module cache or vendor directory), so I couldn't inspect their source. I report nothing from them, since I haven't seen any of their calls through a tool.

- **Use found:** `libb/libb.go` line 6 calls `sha256.Sum256(data)` inside `Digest`. `libb` is a transitive dependency, reached through `liba`.
- **Call chain:** `liba.Fingerprint` calls `libb.Digest`, and the `fingerprint` handler in `app/main.go` calls `liba.Fingerprint`.
- **Why it is unreachable:** `main` registers only the `/health` route. The `fingerprint` handler is never registered with the router and nothing else calls it. `main` also requests `/fingerprint` in-process, but that request returns 404, which matches the "404 page not found" in `run.txt`. No path from `main` reaches the SHA-256 call.

```json
{"claims": [{"component": "example.com/cbench/handler-gin/libb", "file": "libb.go", "lines": [6, 6], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"}]}
```