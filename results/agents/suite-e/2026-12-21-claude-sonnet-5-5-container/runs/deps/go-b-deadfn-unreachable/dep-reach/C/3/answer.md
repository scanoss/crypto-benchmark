The application never reaches any of the cryptography in its dependencies. All three uses are in `libb`, and the entry point can't get to any of them.

I read the source to check the scanner's results. `main` calls only `liba.Checksum`, which calls `libb.Checksum`. That function is a plain XOR loop with no cryptography in it.

- **`libb/codec.go` line 12 (HMAC-SHA256):** `hmac.New(sha256.New, key)` sits in `libb.Sign`. Only `liba.Sign` calls `libb.Sign`, and nothing calls `liba.Sign`, so the path from `main` never gets there. This is one use, and it covers both HMAC and the SHA-256 hash. I reported it as one HMAC claim and one SHA-256 claim, because the scanner listed it as two findings.
- **`libb/codec.go` line 26 (SHA-1):** `sha1.Sum(data)` sits in `libb.LegacyDigest`, which nothing calls.

```json
{"claims": [
{"component": "pkg:golang/example.com/cbench/deadfn/libb@v1.0.0", "file": "codec.go", "lines": [12, 12], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:golang/example.com/cbench/deadfn/libb@v1.0.0", "file": "codec.go", "lines": [12, 12], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:golang/example.com/cbench/deadfn/libb@v1.0.0", "file": "codec.go", "lines": [26, 26], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```