The application's entry point never reaches any dependency cryptography. `main` only prints "hello". The one function that calls into the dependencies, `run`, is never called from `main`.

The chain `run` → `liba.Seal` → `libb.Seal` → `libc.Mac` ends in `libc/libc.go` line 11, `hmac.New(sha256.New, key)`. That single line is the only cryptographic use in the dependencies, and it performs both HMAC-SHA256 and SHA-256. The inventory scanner also marked both findings unreachable. I confirmed this by reading the source of all four packages.

I report that line twice, once as the MAC and once as the hash, both unreachable.

```json
{"claims": [
{"component": "pkg:golang/example.com/cbench/depth3/libc@v1.0.0", "file": "libc.go", "lines": [11, 11], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:golang/example.com/cbench/depth3/libc@v1.0.0", "file": "libc.go", "lines": [11, 11], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"}
]}
```