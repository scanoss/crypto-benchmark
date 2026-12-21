The application reaches one cryptographic use in its dependencies, and it never calls any other.

The call path is `app/main.go` `main` → `run` → `liba.Seal` → `libb.Seal` → `libc.Mac`. `libc.Mac` calls `hmac.New(sha256.New, key)` at line 11 of `libc/libc.go`, then writes the data and returns the sum. That is HMAC-SHA-256 with a hardcoded key.

The `crypto/hmac` and `crypto/sha256` packages are standard library, so they are out of scope. The use is the call site inside the `libc` dependency. `sha256.New` is passed as a function value there, not called separately, so I report one claim.

`liba` and `libb` contain no cryptography of their own. The application imports no other dependency.

```json
{"claims": [{"component": "example.com/cbench/depth3/libc", "file": "libc.go", "lines": [11, 11], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```