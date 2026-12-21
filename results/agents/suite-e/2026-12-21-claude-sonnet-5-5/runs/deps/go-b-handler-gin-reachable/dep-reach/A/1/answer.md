I found one cryptographic use in the dependencies, and the application reaches it. I could only read the local modules, so this is not a full audit.

**Reachable**
- `libb/libb.go`, line 6, is `sha256.Sum256(data)` (SHA-256).
- The call path runs from `main` to the `/fingerprint` route handler, then `liba.Fingerprint` (`liba/liba.go`, line 6), then `libb.Digest`.
- The in-process request in `main` calls that handler, so the path runs with or without the `serve` argument.

**Not checked**
- The third-party modules in `go.mod` (gin, `golang.org/x/crypto`, quic-go, mongo-driver and others) are not in the project directory. They would be in the Go module cache under `~/go`, which I'm not allowed to read. Bash is also denied, so I couldn't search for them another way.
- I therefore have no `unreachable` claims, and I haven't confirmed that those modules contain no cryptographic calls.
- To cover them, add `~/go/pkg/mod` as a readable directory with `/add-dir`, or allow Bash, and I'll continue.

```json
{"claims": [{"component": "example.com/cbench/handler-gin/libb", "file": "libb.go", "lines": [6, 6], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"}]}
```