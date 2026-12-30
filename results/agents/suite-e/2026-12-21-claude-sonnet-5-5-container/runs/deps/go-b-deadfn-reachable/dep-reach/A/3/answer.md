The application's `main` calls `liba.Sign`, which calls `libb.Sign`. That function computes an HMAC with SHA-256 (`hmac.New(sha256.New, key)`) at `libb/codec.go` line 12, so I marked it reachable.

`libb.LegacyDigest` computes a SHA-1 hash at line 26 of the same file. Nothing in `main` or `liba` calls it, so I marked it unreachable.

`libb.Checksum` is a plain XOR loop, not cryptography, so I left it out. I only read the source and did not build or run anything.

```json
{"claims": [
{"component": "example.com/cbench/deadfn/libb", "file": "codec.go", "lines": [12, 12], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "example.com/cbench/deadfn/libb", "file": "codec.go", "lines": [26, 26], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```