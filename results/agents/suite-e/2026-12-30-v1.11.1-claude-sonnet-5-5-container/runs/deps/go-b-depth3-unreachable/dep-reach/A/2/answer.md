The application's entry point never reaches any dependency cryptography.

`main` in `app/main.go` only prints "hello". The function `run` calls `liba.Seal`, but nothing calls `run`. So the chain `liba.Seal` → `libb.Seal` → `libc.Mac` is never executed from `main`.

The only cryptographic use in the dependencies is in `libc/libc.go`, line 11: `hmac.New(sha256.New, key)` in `Mac`. It computes an HMAC with SHA-256. `sha256.New` is passed as an argument there and not called separately, so I report one use. The verdict is unreachable.

`liba` and `libb` contain no cryptographic calls of their own. I only read the source and did not build or run anything.

```json
{"claims": [{"component": "example.com/cbench/depth3/libc", "file": "libc/libc.go", "lines": [11, 13], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```