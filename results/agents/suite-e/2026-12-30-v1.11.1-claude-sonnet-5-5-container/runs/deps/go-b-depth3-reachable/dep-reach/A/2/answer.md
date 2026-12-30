The application reaches one cryptographic use in its dependencies. It is in `libc`, and a call path from `main` runs it:

`main` → `run` → `liba.Seal` → `libb.Seal` → `libc.Mac`

`libc.Mac` builds an HMAC-SHA-256 with `hmac.New(sha256.New, key)` at line 11 of `libc.go`. SHA-256 is only the hash function passed into the HMAC, so I report this as one HMAC use. The `mac.Write` and `mac.Sum` calls on lines 12–13 belong to the same operation.

`liba` and `libb` only forward the call and perform no cryptography themselves. I found no unreachable cryptographic use in any dependency.

```json
{"claims": [{"component": "example.com/cbench/depth3/libc", "file": "libc.go", "lines": [11, 11], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```