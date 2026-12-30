Inventory shows the findings; the HMAC and SHA-256 are on the same line, so I report both.

Two cryptographic uses in the dependencies are reachable from the entry point, and one is not. All three are in `codec.go` of `libb@v1.0.0`, which the application reaches through `liba`. I took these from the scanner's inventory and did not open the source files myself.

- **Reachable:** `codec.go` line 12 calls `hmac.New(sha256.New, key)`. The scanner reports the path `main → liba.Sign → libb.Sign → hmac.New`. The scanner lists this one line as two findings, HMAC and SHA-256, so I report it as two claims.
- **Unreachable:** `codec.go` line 26 calls `sha1.Sum(data)`. The scanner found no call path from the entry point to it.

```json
{"claims": [
{"component": "pkg:golang/example.com/cbench/deadfn/libb@v1.0.0", "file": "codec.go", "lines": [12, 12], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "pkg:golang/example.com/cbench/deadfn/libb@v1.0.0", "file": "codec.go", "lines": [12, 12], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"},
{"component": "pkg:golang/example.com/cbench/deadfn/libb@v1.0.0", "file": "codec.go", "lines": [26, 26], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```