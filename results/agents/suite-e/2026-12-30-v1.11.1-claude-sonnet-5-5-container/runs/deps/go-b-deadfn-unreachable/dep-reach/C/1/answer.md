The inventory scanner returned no findings, so I read the source directly. The application's entry point is `app/main.go`. It calls only `liba.Checksum`, which calls `libb.Checksum`. That function is a plain XOR loop and does no cryptography.

The cryptography is all in `libb/codec.go`, a transitive dependency reached through `liba`. None of it is reached from `main`:

- **Line 12, HMAC-SHA-256:** `libb.Sign` builds the MAC with `hmac.New(sha256.New, key)`. `liba.Sign` calls `libb.Sign`, but `main` never calls `liba.Sign`, so this is unreachable. The `sha256.New` passed in on the same line is part of this one call, so I report it once.
- **Line 26, SHA-1:** `libb.LegacyDigest` calls `sha1.Sum`. Nothing calls `LegacyDigest`, so this is unreachable.

`liba/liba.go` has no cryptographic calls of its own.

```json
{"claims": [
{"component": "example.com/cbench/deadfn/libb", "file": "codec.go", "lines": [12, 12], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "example.com/cbench/deadfn/libb", "file": "codec.go", "lines": [26, 26], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```