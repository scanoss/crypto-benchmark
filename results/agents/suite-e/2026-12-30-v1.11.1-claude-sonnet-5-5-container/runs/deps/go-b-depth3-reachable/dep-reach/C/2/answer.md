The scanner inventory was empty, so I read the source by hand. The only cryptography in the dependencies is one HMAC-SHA256 computation in `libc`, and the application reaches it.

The call path is `main` → `run` → `liba.Seal` → `libb.Seal` → `libc.Mac`. `libc.Mac` is at `libc/libc.go` lines 11–15.

- **Reachable:** `hmac.New(sha256.New, key)` at line 12 creates the HMAC, keyed with a hard-coded key. `mac.Sum(nil)` at line 14 produces the tag. I report these as one HMAC-SHA256 use, covering lines 12–14.
- **Unreachable:** I found none. `liba` and `libb` contain no cryptography of their own.

HMAC-SHA256 is not a quantum-vulnerable public-key algorithm. A 256-bit key is adequate against known quantum attacks. The key in this code is a short hard-coded string, which is a separate weakness.

```json
{"claims": [{"component": "example.com/cbench/depth3/libc", "file": "libc.go", "lines": [12, 14], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```