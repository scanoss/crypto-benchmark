The application reaches one cryptographic use in its dependencies, and nothing in them goes uncalled.

The call chain is `main` → `run` → `liba.Seal` → `libb.Seal` → `libc.Mac`. `libc.Mac` is in `libc/libc.go`. It builds an HMAC-SHA-256 on line 11 with `hmac.New(sha256.New, key)`, using a hardcoded key. It then calls `mac.Write` and `mac.Sum`.

`sha256.New` is passed to `hmac.New` as a function value. It isn't a separate call, so I report the use once, as HMAC. `liba` and `libb` only forward the call and have no cryptography of their own.

```json
{"claims": [{"component": "example.com/cbench/depth3/libc", "file": "libc.go", "lines": [11, 13], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```