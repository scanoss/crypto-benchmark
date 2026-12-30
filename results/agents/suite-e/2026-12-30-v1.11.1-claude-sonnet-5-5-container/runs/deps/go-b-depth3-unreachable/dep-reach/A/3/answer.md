The application never reaches any dependency cryptography from its entry point. I read the source only and did not build or run anything.

- `main()` in `app/main.go` only prints "hello".
- `run()` calls `liba.Seal`, which calls `libb.Seal`, which calls `libc.Mac`. Nothing calls `run()`, so that chain never starts from the entry point.
- The only cryptographic use in any dependency is in `libc/libc.go`, line 11. `Mac` builds `hmac.New(sha256.New, key)`, which is HMAC with SHA-256, and `Write` and `Sum` on the next lines complete the MAC. I report it as one claim, since the HMAC and SHA-256 are set up in a single call.
- `liba` and `libb` only pass data along and contain no cryptographic calls of their own.

```json
{"claims": [{"component": "example.com/cbench/depth3/libc", "file": "libc.go", "lines": [11, 11], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```