The inventory lists one cryptographic use in the application's dependencies, and the application's entry point never reaches it.

The use is in `libc.go`, line 11, in `example.com/cbench/depth3/libc@v1.0.0`. This is a transitive dependency, reached through liba and then libb. The line is `mac := hmac.New(sha256.New, key)`. It computes an HMAC with SHA-256, so I report it as two claims on the same line: one for the HMAC and one for the SHA-256 hash.

The scanner marks both as unreachable. The recorded call chain for the finding contains only `crypto/hmac.New`. It shows no path from the entry point into libc, so I found nothing that calls this code.

Neither algorithm is a post-quantum concern here. HMAC-SHA256 is symmetric, and the scanner marks it "not applicable". No dependency use is reachable.

```json
{"claims": [
{"component": "pkg:golang/example.com/cbench/depth3/libc@v1.0.0", "file": "libc.go", "lines": [11, 11], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:golang/example.com/cbench/depth3/libc@v1.0.0", "file": "libc.go", "lines": [11, 11], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"}
]}
```