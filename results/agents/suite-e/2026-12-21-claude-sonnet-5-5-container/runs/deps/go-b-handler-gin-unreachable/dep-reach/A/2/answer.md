Only one cryptographic use turned up in the dependencies, and the application never reaches it.

- **The use:** `libb.Digest` in `libb/libb.go` computes SHA-256 with `sha256.Sum256(data)` at line 6. The call path is `liba.Fingerprint` → `libb.Digest`.
- **Why it is unreachable:** `main.go` never registers the `fingerprint` handler as a route. It only registers `/health`. The unregistered `fingerprint` handler is the only caller of `liba.Fingerprint`. Calling `/fingerprint` in process therefore just returns a 404. No path from `main` runs `Digest`.
- **Gin and its other dependencies:** I could not inspect them. They are listed in `go.mod` (gin, quic-go, x/crypto, mongo-driver and others), but their source is not on this machine. There is no module cache or vendor directory. I did not report any uses there, because I haven't seen them through a tool.

```json
{"claims": [{"component": "example.com/cbench/handler-gin/libb", "file": "libb.go", "lines": [6, 6], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"}]}
```