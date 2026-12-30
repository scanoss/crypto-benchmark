The application's entry point reaches no dependency cryptography. The scanner inventory was empty, so I read the source directly.

- `main` calls only `liba.Checksum`, which calls `libb.Checksum`. That function is a plain XOR loop and does no cryptography.
- `libb.Sign` uses HMAC with SHA-256 and is called from `liba.Sign`. Nothing reachable from `main` calls it, so it is unreachable.
- `libb.LegacyDigest` uses SHA-1 and has no callers, so it is unreachable.

I report the HMAC and SHA-256 together as one HMAC claim, because `sha256.New` is passed as an argument on the same line as `hmac.New`.

```json
{"claims": [
{"component": "example.com/cbench/deadfn/libb", "file": "codec.go", "lines": [12, 14], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "example.com/cbench/deadfn/libb", "file": "codec.go", "lines": [26, 26], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```