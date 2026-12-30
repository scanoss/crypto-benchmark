The scanner inventory came back empty, so I read the source directly. The only cryptography in the dependencies is in `libb/codec.go`.

- **Reachable:** `libb.Sign` (lines 11–15) computes an HMAC with SHA-256. `main` calls `liba.Sign`, and `liba.Sign` calls `libb.Sign`. The same call also uses SHA-256 as the HMAC's hash, at `sha256.New` on line 12.
- **Unreachable:** `libb.LegacyDigest` (line 25) computes SHA-1. Nothing calls it. `liba` doesn't wrap it and `main` doesn't use it.
- **Not cryptographic:** `libb.Checksum` is a plain XOR loop, so I left it out.

```json
{"claims": [
{"component": "example.com/cbench/deadfn/libb", "file": "codec.go", "lines": [12, 12], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "example.com/cbench/deadfn/libb", "file": "codec.go", "lines": [12, 12], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"},
{"component": "example.com/cbench/deadfn/libb", "file": "codec.go", "lines": [25, 25], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```