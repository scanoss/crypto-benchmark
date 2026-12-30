The app's `main` only prints "hello". `run` calls `liba.Seal`, but nothing calls `run`, so the chain from `main` never reaches the dependencies.

The dependencies contain one cryptographic use. It is in `libc`, in `Mac` at `libc/libc.go` lines 11–13. That function builds an HMAC with SHA-256 using a hard-coded key, writes the data to it and returns the digest. The call chain is `run` → `liba.Seal` → `libb.Seal` → `libc.Mac`. Because `run` is dead code, I mark the use unreachable.

I report the HMAC-SHA-256 as one claim. The `sha256.New` argument on line 11 is the hash inside that HMAC, so I did not list it separately.

```json
{"claims": [{"component": "example.com/cbench/depth3/libc", "file": "libc.go", "lines": [11, 13], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```