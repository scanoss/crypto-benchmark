The inventory lists two cryptographic uses in the dependencies. Both are on one line, `libc.go` line 11, in the `libc` dependency. That line calls `hmac.New(sha256.New, key)`, so it is an HMAC-SHA256 computation. The scanner reports both uses as reachable, with this call path from the entry point:

`app.run` → `liba.Seal` → `libb.Seal` → `libc.Mac` → `crypto/hmac.New`

I took the call path from the scanner's output and did not check it against the source. The inventory found no unreachable cryptographic uses in the dependencies.

Neither use is a post-quantum concern. HMAC and SHA-256 are symmetric primitives, and the scanner marks them "not_applicable".

```json
{"claims": [
{"component": "pkg:golang/example.com/cbench/depth3/libc@v1.0.0", "file": "libc.go", "lines": [11, 11], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "pkg:golang/example.com/cbench/depth3/libc@v1.0.0", "file": "libc.go", "lines": [11, 11], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"}
]}
```