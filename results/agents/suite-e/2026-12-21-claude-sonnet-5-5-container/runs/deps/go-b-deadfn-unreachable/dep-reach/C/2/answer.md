None of the dependency cryptography is reachable from the entry point. The scanner found three uses, all in `libb` (`example.com/cbench/deadfn/libb@v1.0.0`), in `codec.go`. I read the source to check the call paths.

- `app/main.go` calls only `liba.Checksum`, which calls `libb.Checksum`. That function is a plain XOR loop and does no cryptography.
- `libb.Sign` (line 12) uses HMAC-SHA256. The only caller is `liba.Sign`, and nothing calls `liba.Sign`, so it is unreachable. The scanner reports this line twice, once for the HMAC and once for the SHA-256 hash it uses, so there are two claims.
- `libb.LegacyDigest` (line 26) uses SHA-1. Nothing calls it, so it is unreachable.

```json
{"claims": [
{"component": "pkg:golang/example.com/cbench/deadfn/libb@v1.0.0", "file": "codec.go", "lines": [12, 12], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:golang/example.com/cbench/deadfn/libb@v1.0.0", "file": "codec.go", "lines": [12, 12], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:golang/example.com/cbench/deadfn/libb@v1.0.0", "file": "codec.go", "lines": [26, 26], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```