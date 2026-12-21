Only `libb/codec.go` contains cryptographic calls. `main` calls `liba.Sign`, which calls `libb.Sign`, so the HMAC-SHA256 use is reachable. `LegacyDigest` (SHA-1) is never called, so it is unreachable. `Checksum` is an XOR loop, not cryptography.

In `libb/codec.go`, `hmac.New(sha256.New, key)` on line 12 is an HMAC use, and `sha256.New` is passed as its hash. I reported it as one HMAC claim and did not add a separate SHA-256 claim.

```json
{"claims": [
{"component": "example.com/cbench/deadfn/libb", "file": "codec.go", "lines": [12, 14], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "example.com/cbench/deadfn/libb", "file": "codec.go", "lines": [26, 26], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```