The inventory scanner returned no findings, so I read the source directly. The only cryptography in the dependencies is in `libc`, and the application never reaches it.

The dependency chain is `app` → `liba` → `libb` → `libc`:
- `libc.Mac` in `libc/libc.go` computes HMAC-SHA-256. It calls `hmac.New(sha256.New, key)` at line 11, then `Write` and `Sum`.
- `libb.Seal` calls `libc.Mac`, and `liba.Seal` calls `libb.Seal`.
- `app`'s `main` only prints "hello". The one function that calls `liba.Seal` is `run`, and nothing calls `run`.

So no call path from the entry point reaches the HMAC, and I marked it unreachable. The `sha256.New` passed as an argument on that line is only the hash constructor for the HMAC, so I counted line 11 as one HMAC use. The hash is not a separate use.

```json
{"claims": [{"component": "example.com/cbench/depth3/libc", "file": "libc.go", "lines": [11, 11], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```