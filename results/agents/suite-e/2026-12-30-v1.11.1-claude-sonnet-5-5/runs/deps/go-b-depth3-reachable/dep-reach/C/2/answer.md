The inventory tool returned no findings. I read the source directly instead, and I found one cryptographic use in the dependencies. The application reaches it.

The call path is `main` → `run` → `liba.Seal` → `libb.Seal` → `libc.Mac`.

In `libc/libc.go`, `Mac` builds an HMAC-SHA256 with `hmac.New(sha256.New, key)` on line 11. It then calls `mac.Write` and `mac.Sum` on lines 12–13. I recorded the HMAC and the SHA-256 hash as separate claims. They sit on the same call at line 11.

The other dependency files, `liba` and `libb`, only pass the data along. There is no unreachable cryptography in the dependencies.

I treated `liba`, `libb` and `libc` as dependency components. I didn't read any `go.mod`, so I didn't confirm how the package manager installs them.

Both algorithms are symmetric and hash-based, so neither is a quantum-vulnerable public-key primitive. SHA-256 and HMAC-SHA256 are not a post-quantum migration concern.

```json
{"claims": [
{"component": "example.com/cbench/depth3/libc", "file": "libc.go", "lines": [11, 13], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "example.com/cbench/depth3/libc", "file": "libc.go", "lines": [11, 11], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"}
]}
```