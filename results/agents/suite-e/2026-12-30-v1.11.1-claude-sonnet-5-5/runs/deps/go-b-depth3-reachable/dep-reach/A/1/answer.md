The only cryptography in the dependencies is in `libc`, and the application reaches it. `liba` and `libb` contain no cryptographic calls of their own.

The call path is `main` → `run` → `liba.Seal` → `libb.Seal` → `libc.Mac`. `libc.Mac` in `libc/libc.go` is the only place any dependency does cryptography:
- Line 11 creates an HMAC-SHA256 object with `hmac.New(sha256.New, key)`. That is one HMAC use. The `sha256.New` passed in is only a reference to the hash constructor. The hashing happens inside the HMAC.
- Lines 12 and 13 call `mac.Write` and `mac.Sum` on that object. They continue the same operation, so I report them as part of the one claim.

I found no unreachable cryptography. I read the source files only, because shell access was denied. I did not run a call-graph tool.

```json
{"claims": [{"component": "example.com/cbench/depth3/libc", "file": "libc.go", "lines": [11, 13], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```