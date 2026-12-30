The application reaches one cryptographic use in its dependencies, and it never leaves one uncalled.

The call path is `main` → `run` → `liba.Seal` → `libb.Seal` → `libc.Mac`. `libc.Mac` creates an HMAC keyed with SHA-256 using a hardcoded key. It writes the data and returns the sum, at `libc/libc.go` line 11 for `hmac.New` and lines 12–13 for `Write` and `Sum`.

`liba` and `libb` only pass the data along and call no cryptography themselves.

I report the HMAC as one claim spanning lines 11–13. I did not list a separate SHA-256 hash claim. `sha256.New` is passed as a constructor on line 11 and runs only inside the HMAC.

```json
{"claims": [{"component": "example.com/cbench/depth3/libc", "file": "libc.go", "lines": [11, 13], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```