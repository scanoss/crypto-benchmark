The inventory shows one cryptographic use in the dependencies, and the application reaches it from its entry point. It is an HMAC-SHA256 computation at `libc.go` line 11, in `example.com/cbench/depth3/libc@v1.0.0`. The code is `hmac.New(sha256.New, key)`.

The call path is `app.run`, then `liba.Seal`, then `libb.Seal`, then `libc.Mac`, then `crypto/hmac.New`.

The scanner reported this line as two findings, HMAC and SHA-256. I've listed both as claims. Both come from the same line and the same call chain.

The inventory lists no unreachable cryptography in the dependencies.

```json
{"claims": [
{"component": "pkg:golang/example.com/cbench/depth3/libc@v1.0.0", "file": "libc.go", "lines": [11, 11], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "pkg:golang/example.com/cbench/depth3/libc@v1.0.0", "file": "libc.go", "lines": [11, 11], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"}
]}
```