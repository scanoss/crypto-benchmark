I read the source directly, because the inventory scanner returned no findings. The dependencies are two local modules, `liba` and `libb`. Only `libb/codec.go` uses cryptography.

- **Reachable:** `main` calls `liba.Sign`, which calls `libb.Sign`. That function builds an HMAC with SHA-256 at line 12 (`hmac.New(sha256.New, key)`). The SHA-256 hash is passed to HMAC there, so I report one HMAC claim and no separate SHA-256 claim.
- **Unreachable:** `libb.LegacyDigest` computes SHA-1 at line 26 (`sha1.Sum(data)`). Nothing calls it, neither `main` nor `liba`.
- **No crypto:** `libb.Checksum` is only an XOR loop, so I left it out.

```json
{"claims": [
{"component": "example.com/cbench/deadfn/libb", "file": "codec.go", "lines": [12, 12], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "example.com/cbench/deadfn/libb", "file": "codec.go", "lines": [26, 26], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```