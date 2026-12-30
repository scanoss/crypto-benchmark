I found one cryptographic use in the dependencies, and it is reachable. I could only read the project directory, so I did not inspect the third-party modules.

- **Reachable:** `libb/libb.go` line 6 calls `sha256.Sum256`, which is SHA-256. The call path from the entry point is `main` → `r.GET("/fingerprint", fingerprint)` → `fingerprint` → `liba.Fingerprint` → `libb.Digest`. The path runs the same way whether or not `serve` is passed.
- **Unreachable:** I found none, because the project has no source for any other dependency. There is no vendor directory, and the module cache lies outside the readable directories. `app/go.mod` lists gin and many transitive modules, including `golang.org/x/crypto` and `quic-go`. Any cryptography in them is unverified, so I have not reported it as reachable or unreachable.

To cover those modules, I would need read access to the Go module cache (`~/go/pkg/mod`), for example through `/add-dir`, or a `go mod vendor` copy inside the project.

```json
{"claims": [{"component": "example.com/cbench/handler-gin/libb", "file": "libb.go", "lines": [6, 6], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"}]}
```