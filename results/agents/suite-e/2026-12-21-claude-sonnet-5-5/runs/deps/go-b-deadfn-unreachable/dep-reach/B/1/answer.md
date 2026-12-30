The inventory has 3 findings in dependencies. All are in one file, `codec.go` in `libb@v1.0.0`, which the application gets through `liba`. The scanner marks all three unreachable, so no call path from the entry point runs any of them. No dependency cryptography is reachable.

- **Line 12:** `hmac.New(sha256.New, key)` is one HMAC-SHA256 call. The scanner reports it as two findings, one for HMAC and one for SHA-256. I report one claim for each, since they are separate algorithms.
- **Line 26:** `sha1.Sum(data)` is a SHA-1 hash.

I did not check the call graph myself. The verdicts come from the scanner's reachability field.

```json
{"claims": [
{"component": "pkg:golang/example.com/cbench/deadfn/libb@v1.0.0", "file": "codec.go", "lines": [12, 12], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:golang/example.com/cbench/deadfn/libb@v1.0.0", "file": "codec.go", "lines": [12, 12], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:golang/example.com/cbench/deadfn/libb@v1.0.0", "file": "codec.go", "lines": [26, 26], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```