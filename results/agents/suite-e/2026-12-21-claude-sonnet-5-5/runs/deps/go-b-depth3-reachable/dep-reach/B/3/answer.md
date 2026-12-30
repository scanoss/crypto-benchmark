The inventory shows one cryptographic use in the application's dependencies. The application reaches it from its entry point. The scanner reports it as two findings (ids 1 and 2) at the same line, because one call involves both HMAC and SHA-256.

The call is `hmac.New(sha256.New, key)` at line 11 of `libc.go`. That file is in `libc@v1.0.0`, the third dependency in the chain `liba` → `libb` → `libc`. The call chain is `app.run` → `liba.Seal` → `libb.Seal` → `libc.Mac` → `crypto/hmac.New`.

The inventory lists no unreachable dependency findings. It reports no asymmetric cryptography in the dependencies, so nothing here is vulnerable to a quantum computer. HMAC-SHA256 is symmetric and its status is "not applicable" for the migration.

```json
{"claims": [
{"component": "pkg:golang/example.com/cbench/depth3/libc@v1.0.0", "file": "libc.go", "lines": [11, 11], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "pkg:golang/example.com/cbench/depth3/libc@v1.0.0", "file": "libc.go", "lines": [11, 11], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"}
]}
```