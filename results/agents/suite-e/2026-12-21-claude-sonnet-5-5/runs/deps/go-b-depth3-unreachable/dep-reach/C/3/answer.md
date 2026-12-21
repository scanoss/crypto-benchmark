The application's entry point is `main`, which only prints "hello". The only code that reaches cryptography is `run`, and nothing calls `run`. So the one dependency use is unreachable.

The use is in `libc`, which sits at the end of the chain `liba` → `libb` → `libc`. `libc.Mac` at `libc/libc.go` line 11 calls `hmac.New(sha256.New, key)`. That builds an HMAC-SHA256 and so involves both a MAC and a SHA-256 hash. Both are classical symmetric primitives, so neither is affected by quantum attacks on public-key cryptography.

The call path `run` → `liba.Seal` → `libb.Seal` → `libc.Mac` exists in source. But `main` never calls `run`, so no path from the entry point reaches it. This matches the scanner's "unreachable" result for both findings.

The scanner reports two findings on the same line, one for HMAC and one for SHA-256. I've listed both as claims.

```json
{"claims": [
{"component": "pkg:golang/example.com/cbench/depth3/libc@v1.0.0", "file": "libc/libc.go", "lines": [11, 11], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:golang/example.com/cbench/depth3/libc@v1.0.0", "file": "libc/libc.go", "lines": [11, 11], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"}
]}
```