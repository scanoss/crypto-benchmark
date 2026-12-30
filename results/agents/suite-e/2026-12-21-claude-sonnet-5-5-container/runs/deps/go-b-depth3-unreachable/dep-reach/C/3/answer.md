The application never reaches the dependencies' cryptography. `main` only prints "hello", and nothing calls `run`.

The only cryptographic use in a dependency is in `libc` (`example.com/cbench/depth3/libc@v1.0.0`). It sits at the end of the chain `liba.Seal` → `libb.Seal` → `libc.Mac`. Only `run` calls `liba.Seal`, and `run` is itself never called. `libc.go` line 11 is `hmac.New(sha256.New, key)`. That one call is an HMAC-SHA256 MAC and a SHA-256 hash, so I report it as two claims on the same line, both unreachable.

I confirmed this by reading `app/main.go` and the `liba`, `libb` and `libc` sources. The scanner's inventory also lists exactly these two findings, both marked unreachable. Neither is a post-quantum concern, since HMAC-SHA256 and SHA-256 are symmetric and hash primitives.

```json
{"claims": [
{"component": "pkg:golang/example.com/cbench/depth3/libc@v1.0.0", "file": "libc.go", "lines": [11, 11], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:golang/example.com/cbench/depth3/libc@v1.0.0", "file": "libc.go", "lines": [11, 11], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"}
]}
```