The inventory scanner returned no findings, so I read the source directly. The application has one cryptographic use in its dependencies, and the application never reaches it.

- **Where it is:** `libc/libc.go`, line 11, in `Mac`. It computes HMAC-SHA-256 with `hmac.New(sha256.New, key)`, using a hardcoded key.
- **Call chain:** `Mac` is called by `libb.Seal`, which is called by `liba.Seal`, which is called by `run` in `app/main.go`.
- **Why it is unreachable:** `main` only prints "hello" and never calls `run`. No path from the entry point reaches `Mac`.

I reported the HMAC and its SHA-256 hash as one claim, since they are a single call.

```json
{"claims": [{"component": "example.com/cbench/depth3/libc", "file": "libc.go", "lines": [11, 11], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```