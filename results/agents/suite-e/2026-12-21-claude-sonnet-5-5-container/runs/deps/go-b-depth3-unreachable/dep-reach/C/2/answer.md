The application never reaches any dependency cryptography. `main` only prints "hello". The one function that calls into the dependencies, `run`, is never called from `main`.

The dependency chain is `app` → `liba` → `libb` → `libc`. `run` calls `liba.Seal`, which calls `libb.Seal`, which calls `libc.Mac`. `libc.Mac` is the only cryptographic code in any dependency. At line 11 of `libc/libc.go` it calls `hmac.New(sha256.New, key)`. That is one HMAC-SHA256 use. The scanner reported it as two findings, one for HMAC and one for SHA-256, both on that line and both marked unreachable. I checked the source by hand and agree.

Both claims are on that same call, so they carry the same line range and the same verdict.

```json
{"claims": [
{"component": "pkg:golang/example.com/cbench/depth3/libc@v1.0.0", "file": "libc.go", "lines": [11, 11], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:golang/example.com/cbench/depth3/libc@v1.0.0", "file": "libc.go", "lines": [11, 11], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"}
]}
```