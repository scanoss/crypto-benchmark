The inventory lists two findings in the dependencies, and both are reachable. They sit on one line, `libc.go:11`, in `example.com/cbench/depth3/libc@v1.0.0`. The line is `hmac.New(sha256.New, key)`, which creates an HMAC-SHA-256 and so involves a SHA-256 hash and an HMAC. The call chain from the entry point is `app.run` → `liba.Seal` → `libb.Seal` → `libc.Mac` → `hmac.New`. I did not open the source files myself, so this rests on the scanner's output.

No dependency cryptography was reported as unreachable. HMAC-SHA-256 is symmetric and hash-based, so it is not a post-quantum migration concern.

```json
{"claims": [
{"component": "pkg:golang/example.com/cbench/depth3/libc@v1.0.0", "file": "libc.go", "lines": [11, 11], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "pkg:golang/example.com/cbench/depth3/libc@v1.0.0", "file": "libc.go", "lines": [11, 11], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"}
]}
```