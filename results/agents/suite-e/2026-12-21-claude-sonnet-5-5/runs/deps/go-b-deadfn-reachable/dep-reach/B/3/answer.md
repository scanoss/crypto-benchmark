Three uses were found inside dependencies. Two are reachable and one is not.

- **libb `codec.go` line 12:** `hmac.New(sha256.New, key)` is reachable. The call chain is `liba.Sign`, then `libb.Sign`, then `hmac.New`, and it starts from `main`. The scanner reported this as two findings, HMAC and SHA-256. I've listed both against the same line.
- **libb `codec.go` line 26:** `sha1.Sum(data)` is unreachable. No call path from the entry point reaches it.

```json
{"claims": [
{"component": "pkg:golang/example.com/cbench/deadfn/libb@v1.0.0", "file": "codec.go", "lines": [12, 12], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "pkg:golang/example.com/cbench/deadfn/libb@v1.0.0", "file": "codec.go", "lines": [12, 12], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"},
{"component": "pkg:golang/example.com/cbench/deadfn/libb@v1.0.0", "file": "codec.go", "lines": [26, 26], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```