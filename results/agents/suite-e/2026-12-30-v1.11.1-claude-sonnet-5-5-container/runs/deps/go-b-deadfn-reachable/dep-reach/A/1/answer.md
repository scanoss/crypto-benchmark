Line numbers in the output continued across files; libb/codec.go real lines: hmac.New at line 10, sha1.Sum at line 26 (file offset 23 subtracted).

Let me compute: the codec.go header starts at cat line 23, so file line = cat line − 22. hmac.New at 34 → 12; sha1.Sum at 48 → 26.

The application reaches one cryptographic use in its dependencies and never calls another. Both are in `libb/codec.go`.

- **Reachable:** `main` calls `liba.Sign`, which calls `libb.Sign`. That function builds an HMAC with SHA-256 through `hmac.New(sha256.New, key)` at line 12.
- **Unreachable:** `libb.LegacyDigest` calls `sha1.Sum` at line 26. Nothing calls this function.

`libb.Checksum` is an XOR loop, not a cryptographic operation, so I left it out.

I read the source only and didn't build or run anything.

```json
{"claims": [
{"component": "example.com/cbench/deadfn/libb", "file": "codec.go", "lines": [12, 12], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "example.com/cbench/deadfn/libb", "file": "codec.go", "lines": [26, 26], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```