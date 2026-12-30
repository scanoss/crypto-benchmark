The application reaches one cryptographic use in its dependencies, and it never calls any other.

The call path is `main` → `run` → `liba.Seal` → `libb.Seal` → `libc.Mac`. In `libc/libc.go`, `Mac` calls `hmac.New(sha256.New, key)` on line 11. That builds an HMAC-SHA-256 with a hardcoded key, and the code then writes the data to it and takes the sum.

I counted that as one HMAC use. `sha256.New` there is passed as a function value, not called, so I did not report SHA-256 as a separate use. `liba` and `libb` only pass data along and contain no cryptography of their own.

I found no unreachable cryptographic code in the dependencies. I read the source by hand and did not run any call-graph tool.

```json
{"claims": [{"component": "example.com/cbench/depth3/libc", "file": "libc.go", "lines": [11, 11], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```