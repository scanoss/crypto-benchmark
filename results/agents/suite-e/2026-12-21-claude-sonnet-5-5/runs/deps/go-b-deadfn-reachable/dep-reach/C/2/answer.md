The inventory lists three cryptographic uses in dependencies, all in `libb`'s `codec.go`. I didn't open the source, so the verdicts come from the scanner's call chains.

- **Reachable:** `libb.Sign` runs `hmac.New(sha256.New, key)` at line 12. The path from `main` is `liba.Sign` → `libb.Sign` → `crypto/hmac.New`. That one line is a use of both HMAC and SHA-256, so I made two claims for it.
- **Unreachable:** line 26 computes `sha1.Sum(data)`. The scanner found no call path to it from the entry point, so the application never calls it.

```json
{"claims": [
{"component": "pkg:golang/example.com/cbench/deadfn/libb@v1.0.0", "file": "codec.go", "lines": [12, 12], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "pkg:golang/example.com/cbench/deadfn/libb@v1.0.0", "file": "codec.go", "lines": [12, 12], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"},
{"component": "pkg:golang/example.com/cbench/deadfn/libb@v1.0.0", "file": "codec.go", "lines": [26, 26], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```