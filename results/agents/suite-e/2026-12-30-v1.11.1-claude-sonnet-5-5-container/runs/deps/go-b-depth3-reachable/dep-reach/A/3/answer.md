The call path is `main` → `run` → `liba.Seal` → `libb.Seal` → `libc.Mac`. Only one cryptographic use exists in the dependencies, and it is reachable. It is the `hmac.New(sha256.New, key)` call in `libc/libc.go` (line 12), which computes HMAC-SHA-256 over the data. I read the source of `app`, `liba`, `libb` and `libc` but did not build or run anything. No dependency has cryptography that the application never calls.

```json
{"claims": [{"component": "example.com/cbench/depth3/libc", "file": "libc.go", "lines": [12, 14], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```