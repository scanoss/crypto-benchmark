I could only audit the project's own local dependencies, `liba` and `libb`. The third-party modules in `app/go.mod` (gin, quic-go, golang.org/x/crypto, mongo-driver and the rest) are outside the folder I'm allowed to read. They aren't installed under the project, and the module cache in `~/go` is blocked. Any crypto in those modules is therefore not covered here.

**What I found in the two local dependencies:**
- `libb/libb.go`, line 6: `sha256.Sum256(data)` computes SHA-256. It is **reachable**. `main` registers the `fingerprint` handler, which calls `liba.Fingerprint`, which calls `libb.Digest`. This path runs both with `serve` and in the default in-process request to `/fingerprint?data=hello`.
- `liba/liba.go` makes no crypto call of its own. It only forwards to `libb.Digest`.
- I found no unreachable crypto in `liba` or `libb`.

To cover gin and its transitive modules, I need read access to the Go module cache, which `/add-dir ~/go` would give. Bash is also denied in this session, so I couldn't run `go mod vendor` or `go list` either.

```json
{"claims": [{"component": "example.com/cbench/handler-gin/libb", "file": "libb.go", "lines": [6, 6], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"}]}
```