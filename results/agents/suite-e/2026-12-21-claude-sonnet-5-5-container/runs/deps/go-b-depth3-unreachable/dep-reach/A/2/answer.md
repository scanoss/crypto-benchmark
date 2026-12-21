The application's entry point never reaches any dependency cryptography. I found one cryptographic use, and it is unreachable.

- `main()` in `app/main.go` only calls `fmt.Println("hello")`.
- `run()` calls `liba.Seal`, but nothing calls `run`, so it is dead code. The chain `liba.Seal` → `libb.Seal` → `libc.Mac` is therefore never entered from `main`.
- `libc/libc.go` lines 11–13 hold the only cryptographic use. `hmac.New(sha256.New, key)` builds an HMAC-SHA-256, and the `Write` and `Sum` calls on lines 12–13 feed and finish it. I reported it as one claim, HMAC.
- `liba` and `libb` contain no cryptography of their own.

```json
{"claims": [{"component": "example.com/cbench/depth3/libc", "file": "libc.go", "lines": [11, 13], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```