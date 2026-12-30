The scanner inventory returned no findings, so I read the source directly. The application (`app/main.go`) calls only `liba.Sign`, which calls `libb.Sign`. The cryptographic uses are all in `libb/codec.go`, a transitive dependency.

- **Reachable:** `libb.Sign` is called from `main` through `liba.Sign`. Line 12, `hmac.New(sha256.New, key)`, computes an HMAC with SHA-256. I report it as one HMAC claim and don't count the `sha256.New` argument separately.
- **Unreachable:** `libb.LegacyDigest` is never called, directly or indirectly. Line 26, `sha1.Sum(data)`, computes a SHA-1 hash and is dead code.
- **No crypto:** `libb.Checksum` is an XOR loop and uses no cryptography.
- **`liba`:** it has no cryptographic calls of its own.

```json
{"claims": [
{"component": "example.com/cbench/deadfn/libb", "file": "codec.go", "lines": [12, 12], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "example.com/cbench/deadfn/libb", "file": "codec.go", "lines": [26, 26], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```