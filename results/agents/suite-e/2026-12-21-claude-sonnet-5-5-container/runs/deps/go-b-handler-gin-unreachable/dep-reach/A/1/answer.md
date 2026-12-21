I found one cryptographic use in the dependencies, and the application never reaches it. The module cache isn't on this machine, so I could only read the two local libraries (`liba` and `libb`). I couldn't inspect gin, `golang.org/x/crypto`, quic-go or any other third-party dependency, so I report nothing for them.

- **Unreachable:** `libb/libb.go` line 6 calls `sha256.Sum256` inside `Digest`. The call chain is `liba.Fingerprint` → `libb.Digest`. `liba.Fingerprint` is called only from the `fingerprint` handler in `app/main.go`. `main()` never registers that handler. It registers only `/health`, so no path from `main` runs the SHA-256 call.
- **Why the output can mislead:** the in-process request in `main()` asks for `/fingerprint`. That route doesn't exist, so it returns 404.

```json
{"claims": [{"component": "example.com/cbench/handler-gin/libb", "file": "libb.go", "lines": [6, 6], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"}]}
```