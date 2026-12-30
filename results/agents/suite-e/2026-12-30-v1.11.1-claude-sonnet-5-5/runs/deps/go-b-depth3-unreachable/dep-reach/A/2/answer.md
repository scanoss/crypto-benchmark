The only cryptography in the dependencies is in `libc`, in `libc.go` at line 11. It is unreachable from the entry point.

`main()` only prints "hello". The function `run()` calls `liba.Seal`, then `libb.Seal`, then `libc.Mac`, which computes an HMAC-SHA256. Nothing calls `run()`, so no call path from `main` reaches `libc.Mac`.

I counted `hmac.New(sha256.New, key)` as one use, an HMAC that uses SHA-256, on line 11. I didn't claim the `mac.Write` and `mac.Sum` calls on lines 12 and 13 separately. I also didn't claim `sha256.New`, which is only passed as a function value. `liba` and `libb` contain no cryptography of their own.

```json
{"claims": [{"component": "example.com/cbench/depth3/libc", "file": "libc.go", "lines": [11, 11], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```