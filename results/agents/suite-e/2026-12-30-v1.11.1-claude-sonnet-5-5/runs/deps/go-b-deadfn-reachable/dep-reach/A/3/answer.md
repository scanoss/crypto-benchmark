Two cryptographic uses in the dependencies: one is reachable from `main` and one is not. The dependencies are `liba` and `libb`, and `libb` is pulled in through `liba`. I read the source files only and did not build or run anything.

- **Reachable:** `main` calls `liba.Sign`, which calls `libb.Sign`. That function computes HMAC-SHA256 with a hard-coded key at `libb/codec.go` line 12. I report the HMAC (line 12) and the SHA-256 hash it is built on (line 12) as separate claims, both reachable.
- **Unreachable:** `libb.LegacyDigest` computes SHA-1 at `libb/codec.go` line 26. Nothing in `liba` or the app calls it.
- **Not cryptographic:** `libb.Checksum` is only an XOR loop, so I did not report it.

```json
{"claims": [
{"component": "example.com/cbench/deadfn/libb", "file": "codec.go", "lines": [12, 12], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "example.com/cbench/deadfn/libb", "file": "codec.go", "lines": [12, 12], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"},
{"component": "example.com/cbench/deadfn/libb", "file": "codec.go", "lines": [26, 26], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```