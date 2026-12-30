The scanner inventory was empty, so I read the source directly. The application's `main` only prints "hello". The function `run`, which calls `liba.Seal`, is never called from `main`.

The one cryptographic use in the dependencies is in `libc`. The chain is `liba.Seal`, then `libb.Seal`, then `libc.Mac`, which computes an HMAC-SHA256. Nothing reachable from `main` calls it, so I marked it unreachable.

I report the HMAC (`hmac.New`, `mac.Write`, `mac.Sum`) as a single use at lines 11–13. I don't report `sha256.New` separately, because it is only the hash function passed to the HMAC. The `libc` file also holds a hard-coded key at line 8, but a key variable isn't a cryptographic call.

```json
{"claims": [{"component": "example.com/cbench/depth3/libc", "file": "libc.go", "lines": [11, 13], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```