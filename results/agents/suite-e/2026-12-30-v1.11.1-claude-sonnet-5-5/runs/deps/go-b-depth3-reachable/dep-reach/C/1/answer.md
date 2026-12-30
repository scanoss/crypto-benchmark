The scanner inventory came back empty, so I read the source by hand. The dependency chain has one cryptographic use, and the application reaches it.

The call path is `main` → `run` → `liba.Seal` → `libb.Seal` → `libc.Mac`.

In `libc/libc.go`, line 11 calls `hmac.New(sha256.New, key)`. That creates an HMAC-SHA-256 object, with the key hardcoded as `cbench-suite-b-key`. Lines 12 and 13 then run the MAC: `mac.Write(data)` and `mac.Sum(nil)`. I report all of it as one HMAC use on lines 11–13. The SHA-256 hash is only the underlying function of that HMAC, so I don't list it as a separate use.

`liba` and `libb` contain no cryptography of their own. Every cryptographic use in the dependencies is reachable, and none is unreachable. HMAC-SHA-256 is a symmetric primitive, so it is not directly exposed to quantum attacks on public-key cryptography.

```json
{"claims": [{"component": "example.com/cbench/depth3/libc", "file": "libc.go", "lines": [11, 13], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```