Two cryptographic uses sit in dependencies, both in `libb`. The inventory tool returned no findings, so I read the source directly.

The call chain starts at `app/main.go`, where `main` calls `liba.Sign`. That calls `libb.Sign`, which computes HMAC-SHA256.

- **Reachable:** `libb/codec.go` line 12, `hmac.New(sha256.New, key)`. This is HMAC with SHA-256. I recorded it as one HMAC claim, not a separate SHA-256 claim, because `sha256.New` is only passed to `hmac.New`.
- **Unreachable:** `libb/codec.go` line 26, `sha1.Sum(data)` in `LegacyDigest`. Nothing in the application or in `liba` calls `LegacyDigest`.

`libb.Checksum` is an XOR loop with no cryptography. `liba.Checksum` is also never called.

```json
{"claims": [
{"component": "example.com/cbench/deadfn/libb", "file": "codec.go", "lines": [12, 12], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "example.com/cbench/deadfn/libb", "file": "codec.go", "lines": [26, 26], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```