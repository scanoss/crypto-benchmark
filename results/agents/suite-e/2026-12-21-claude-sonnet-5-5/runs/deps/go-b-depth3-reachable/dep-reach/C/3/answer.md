The inventory lists one cryptographic call in the dependencies, at `libc.go` line 11. The scanner reports it as two findings, HMAC and SHA-256, because `hmac.New(sha256.New, key)` does both on that line.

Both findings are reachable. The call chain is `app.run` → `liba.Seal` → `libb.Seal` → `libc.Mac` → `hmac.New`. The inventory shows no unreachable uses in the dependencies. I relied only on the inventory and did not open the source files.

Neither algorithm is a post-quantum concern. The scanner marks both "not_applicable", since HMAC-SHA256 is symmetric.

```json
{"claims": [
{"component": "pkg:golang/example.com/cbench/depth3/libc@v1.0.0", "file": "libc.go", "lines": [11, 11], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "pkg:golang/example.com/cbench/depth3/libc@v1.0.0", "file": "libc.go", "lines": [11, 11], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"}
]}
```