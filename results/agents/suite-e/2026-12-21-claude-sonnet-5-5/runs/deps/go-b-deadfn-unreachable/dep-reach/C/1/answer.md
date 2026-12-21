The application's entry point is `app/main.go`. Its `main` calls only `liba.Checksum`, which calls `libb.Checksum`. That function is a plain XOR loop and uses no cryptography. All three cryptographic uses in the dependencies are in `libb/codec.go`, and no call path from `main` reaches any of them:

- **`libb.Sign` (line 12):** it computes HMAC-SHA256. `liba.Sign` wraps it, but `main` never calls `liba.Sign`. The inventory records this as one HMAC use and one SHA-256 use on the same line, so I report two claims.
- **`libb.LegacyDigest` (line 26):** it computes SHA-1. Nothing in the application calls it.

I read the three Go files and the inventory scanner's output. I did not run a call-graph tool.

```json
{"claims": [
{"component": "pkg:golang/example.com/cbench/deadfn/libb@v1.0.0", "file": "libb/codec.go", "lines": [12, 12], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:golang/example.com/cbench/deadfn/libb@v1.0.0", "file": "libb/codec.go", "lines": [12, 12], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:golang/example.com/cbench/deadfn/libb@v1.0.0", "file": "libb/codec.go", "lines": [26, 26], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```