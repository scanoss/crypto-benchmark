The inventory lists one cryptographic use in the dependencies, and the entry point reaches it. It is at line 11 of `libc.go`, in `libc@v1.0.0`: `hmac.New(sha256.New, key)`, an HMAC-SHA256 computation.

The call path is `app.run` → `liba.Seal` → `libb.Seal` → `libc.Mac` → `crypto/hmac.New`.

The scanner reported this line as two findings, HMAC and SHA-256. I give both as claims, since SHA-256 is a separate algorithm even though both come from the same call.

No dependency cryptography is unreachable, because the inventory has no other findings. Both algorithms are symmetric or hash-based and carry no quantum-vulnerable public-key use. The scanner marks their post-quantum status as not applicable.

```json
{"claims": [
{"component": "pkg:golang/example.com/cbench/depth3/libc@v1.0.0", "file": "libc.go", "lines": [11, 11], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "pkg:golang/example.com/cbench/depth3/libc@v1.0.0", "file": "libc.go", "lines": [11, 11], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"}
]}
```