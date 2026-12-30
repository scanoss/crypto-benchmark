The inventory scanner returned no findings, so I read the source directly. The app has three dependencies (liba, libb and libc), and only one cryptographic use appears in them.

The call chain is `main` → `run` → `liba.Seal` → `libb.Seal` → `libc.Mac`. `libc.Mac` is at `libc/libc.go` lines 11–15. It computes an HMAC-SHA256 with a hard-coded key, and the entry point reaches it, so I mark it reachable. `hmac.New(sha256.New, key)` is on line 12, and it also uses SHA-256, so I report the HMAC and the SHA-256 hash as separate claims.

I found no cryptographic use in liba or libb. I found no unreachable cryptography either, because the dependencies contain nothing else.

```json
{"claims": [{"component": "example.com/cbench/depth3/libc", "file": "libc.go", "lines": [12, 14], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}, {"component": "example.com/cbench/depth3/libc", "file": "libc.go", "lines": [12, 12], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"}]}
```