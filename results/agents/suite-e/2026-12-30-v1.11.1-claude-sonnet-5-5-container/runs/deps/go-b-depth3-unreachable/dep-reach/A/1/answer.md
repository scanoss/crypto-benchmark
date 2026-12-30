The application never reaches any of the cryptography in its dependencies. `main()` only prints "hello". The function `run` calls `liba.Seal`, but nothing calls `run`, so the chain below is dead code from the entry point.

The chain is `run` → `liba.Seal` → `libb.Seal` → `libc.Mac`. `libc.Mac` is the only cryptographic use in any dependency. It computes an HMAC with SHA-256 through `hmac.New(sha256.New, key)` at `libc/libc.go` lines 11–13, using a hardcoded key. I treated `sha256.New` as the hash function passed to the HMAC rather than a separate call, so I made one claim for it.

`liba` and `libb` contain no cryptographic calls of their own.

```json
{"claims": [{"component": "example.com/cbench/depth3/libc", "file": "libc.go", "lines": [11, 13], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```