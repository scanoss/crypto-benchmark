I could only confirm one cryptographic use in the dependencies, and it is reachable from the entry point.

- **Reachable:** `libb/libb.go` line 6 calls `sha256.Sum256`. The call path is `main` → the `/fingerprint` handler → `liba.Fingerprint` → `libb.Digest`. `liba` and `libb` are local modules that `app/go.mod` pulls in with `replace` directives.
- **Not checked:** `gin` and the other third-party dependencies (`quic-go`, `golang.org/x/crypto`, `mongo-driver` and so on) are listed in `app/go.mod` but aren't installed here. There is no module cache and no vendor directory, and the `go` tool isn't available either. I couldn't read their source, so I report no uses in them. I also can't say which of them have cryptography the app never calls, so there are no "unreachable" claims.

```json
{"claims": [{"component": "example.com/cbench/handler-gin/libb", "file": "libb.go", "lines": [6, 6], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"}]}
```