The scanner inventory was empty (0 findings). I read the source directly to check it. The application reaches one cryptographic use in its dependencies, and I found no unreachable ones.

The call chain is `main` → `run` → `liba.Seal` → `libb.Seal` → `libc.Mac`. In `libc/libc.go` line 55, `Mac` calls `hmac.New(sha256.New, key)`. That is an HMAC-SHA-256 with a hardcoded key. The same function then computes the tag at lines 56–57 with `mac.Write` and `mac.Sum`. I report the use once, at line 55, as an HMAC claim.

HMAC-SHA-256 is a symmetric primitive. Grover's algorithm only halves its effective strength, and a 256-bit hash stays adequate, so I see no post-quantum migration need here.

```json
{"claims": [{"component": "example.com/cbench/depth3/libc", "file": "libc.go", "lines": [55, 55], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```