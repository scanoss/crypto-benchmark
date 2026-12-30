The only cryptography in the dependencies is in `libc`, and the application never reaches it from `main`.

- **Call chain:** `run` calls `liba.Seal`, which calls `libb.Seal`, which calls `libc.Mac`. `libc.Mac` computes an HMAC-SHA256.
- **Why it is unreachable:** `main` only calls `fmt.Println("hello")`. Nothing calls `run`, so nothing runs the chain from the entry point.
- **Inventory:** the scanner inventory returned no findings, so this comes from reading the source of `app`, `liba`, `libb` and `libc`.
- **What I reported:** one claim, the `hmac.New(sha256.New, key)` call at line 11 of `libc/libc.go`. I did not report `sha256.New` separately, because the code passes it as a function value and doesn't call it. The HMAC call is the use.
- **Not in scope:** `liba` and `libb` contain no cryptography of their own.

```json
{"claims": [{"component": "example.com/cbench/depth3/libc", "file": "libc.go", "lines": [11, 13], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```