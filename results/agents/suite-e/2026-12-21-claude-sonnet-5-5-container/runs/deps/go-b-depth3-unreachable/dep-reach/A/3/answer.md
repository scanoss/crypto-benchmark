The application's `main` only prints "hello". `run` is never called from `main`, so it is dead code. That makes the one cryptographic use in the dependencies unreachable.

The call chain is `run` → `liba.Seal` → `libb.Seal` → `libc.Mac`. `libc.Mac` computes an HMAC-SHA-256 at `libc/libc.go` line 11, which is the only cryptographic call in any dependency. I did not build or run the code. I read the source in `app`, `liba`, `libb` and `libc`.

I made one claim, for the `hmac.New(sha256.New, key)` call. It is HMAC, with SHA-256 as the underlying hash. The `mac.Write` and `mac.Sum` calls on lines 12–13 are part of the same operation, so I did not report them separately.

```json
{"claims": [{"component": "example.com/cbench/depth3/libc", "file": "libc.go", "lines": [11, 11], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```