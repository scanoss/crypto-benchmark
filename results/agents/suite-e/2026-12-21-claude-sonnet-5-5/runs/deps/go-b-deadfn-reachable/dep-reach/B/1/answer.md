The inventory shows three cryptographic uses in dependencies. All are in `libb`, which `liba` pulls in. Two are reachable from the application's entry point and one is not.

- **Reachable:** `codec.go` line 12 in `libb` calls `hmac.New(sha256.New, key)`. That is one HMAC use and one SHA-256 use on the same line. The call path is `main` → `liba.Sign` → `libb.Sign` → `crypto/hmac.New`.
- **Unreachable:** `codec.go` line 26 in `libb` calls `sha1.Sum(data)`. No call path from the entry point reaches it.

I report line 12 as two claims, HMAC and SHA-256, because it performs both operations.

```json
{"claims": [
{"component": "pkg:golang/example.com/cbench/deadfn/libb@v1.0.0", "file": "codec.go", "lines": [12, 12], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "pkg:golang/example.com/cbench/deadfn/libb@v1.0.0", "file": "codec.go", "lines": [12, 12], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"},
{"component": "pkg:golang/example.com/cbench/deadfn/libb@v1.0.0", "file": "codec.go", "lines": [26, 26], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```