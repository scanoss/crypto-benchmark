The application never reaches the one cryptographic use in its dependencies.

The call chain is `app.run` → `liba.Seal` → `libb.Seal` → `libc.Mac` → HMAC-SHA256. But `main` only prints "hello" and never calls `run`, so no path from the entry point gets to `libc.Mac`.

The use is in `libc/libc.go`, line 11: `hmac.New(sha256.New, key)`. It computes an HMAC with SHA-256 and a hardcoded key. `sha256.New` is passed in as the hash constructor, so I counted line 11 as one HMAC use. The `Write` and `Sum` calls on lines 12–13 belong to the same MAC.

`liba` and `libb` contain no cryptography of their own.

I read the source files only. I didn't build the project or run a call-graph tool.

```json
{"claims": [{"component": "example.com/cbench/depth3/libc", "file": "libc.go", "lines": [11, 11], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```