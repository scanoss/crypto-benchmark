All of the cryptography in the dependencies sits in `libb/codec.go`, and the application never reaches any of it.

The entry point, `main`, calls only `liba.Checksum`. That calls `libb.Checksum`, which is an XOR loop and performs no cryptographic operation.

Two uses in `libb` are never called from `main`:
- **`libb.Sign` (lines 58–60):** it builds an HMAC with SHA-256 (`hmac.New(sha256.New, key)`). Only `liba.Sign` calls it, and nothing in `main` calls `liba.Sign`. I report one HMAC claim for the `hmac.New` call and no separate SHA-256 claim, because `sha256.New` is only passed to it as an argument.
- **`libb.LegacyDigest` (line 72):** it computes SHA-1 with `sha1.Sum`. Nothing in the project calls it.

```json
{"claims": [
{"component": "example.com/cbench/deadfn/libb", "file": "codec.go", "lines": [58, 58], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "example.com/cbench/deadfn/libb", "file": "codec.go", "lines": [72, 72], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```