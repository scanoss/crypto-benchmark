The only cryptography in the dependencies is in `libc/libc.go`, line 11, and the application never reaches it. That line is `hmac.New(sha256.New, key)`, which is an HMAC-SHA256 MAC built on SHA-256.

The call chain exists in the code: `liba.Seal` calls `libb.Seal`, which calls `libc.Mac`, which runs that line. But the only caller of `liba.Seal` is `run()` in `app/main.go`. `main()` only prints "hello" and never calls `run()`, so no path from the entry point reaches the crypto. The scanner also marks both findings unreachable.

I report two claims for the same line, one for the HMAC and one for the SHA-256 hash, because the scanner lists them as separate findings.

```json
{"claims": [
{"component": "pkg:golang/example.com/cbench/depth3/libc@v1.0.0", "file": "libc.go", "lines": [11, 11], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:golang/example.com/cbench/depth3/libc@v1.0.0", "file": "libc.go", "lines": [11, 11], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"}
]}
```