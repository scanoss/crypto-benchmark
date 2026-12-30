The application's entry point never reaches any cryptography in its dependencies. The inventory tool returned no findings, so I read the source directly.

- **Entry point:** `main()` in `app/main.go` only calls `fmt.Println("hello")`.
- **Dead code:** `run()` calls `liba.Seal`, but nothing calls `run()`, so no path leaves `main`.
- **Call chain, if `run()` were called:** `liba.Seal` calls `libb.Seal`, which calls `libc.Mac`.
- **The one use:** `libc.Mac` in `libc/libc.go` line 11 computes HMAC-SHA256 with a hard-coded key. The `sha256.New` there is only the hash passed to `hmac.New`, so I report one HMAC claim and no separate SHA-256 claim.
- **Verdict:** unreachable, because no call path from `main` runs it.

```json
{"claims": [{"component": "example.com/cbench/depth3/libc", "file": "libc.go", "lines": [11, 13], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```