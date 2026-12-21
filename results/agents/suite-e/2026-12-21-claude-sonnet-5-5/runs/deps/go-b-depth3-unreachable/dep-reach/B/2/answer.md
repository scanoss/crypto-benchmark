The inventory shows one cryptographic use in the dependencies, and the application never reaches it.

- **Where:** `libc.go` line 11, in `example.com/cbench/depth3/libc@v1.0.0`. The dependency chain is liba → libb → libc.
- **What:** `hmac.New(sha256.New, key)` computes an HMAC-SHA256. The scanner listed it as two findings, HMAC and SHA-256, but both come from this one call, so I report it once, as HMAC.
- **Reachability:** the scanner marks it unreachable. I did not trace the call path myself.
- **Post-quantum status:** HMAC-SHA256 is a symmetric primitive and the scanner reports it as not applicable to the post-quantum migration.

There are no reachable cryptographic uses in the dependencies.

```json
{"claims": [{"component": "pkg:golang/example.com/cbench/depth3/libc@v1.0.0", "file": "libc.go", "lines": [11, 11], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```