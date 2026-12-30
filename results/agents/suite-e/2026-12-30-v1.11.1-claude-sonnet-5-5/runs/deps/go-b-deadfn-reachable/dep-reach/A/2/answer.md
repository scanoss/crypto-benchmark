The application's entry point is `main`. It calls `liba.Sign`, which calls `libb.Sign`. That function uses HMAC-SHA256, so it is reachable.

Dependency `libb` has two other functions:
- `Checksum` is an XOR loop and does no cryptography.
- `LegacyDigest` calls SHA-1 at line 26. Nothing in the application or `liba` calls it, so it is unreachable.

I counted `hmac.New(sha256.New, key)` as one HMAC use, not a separate SHA-256 hash use. `sha256.New` is only passed to it as the hash constructor. The `mac.Write` and `mac.Sum` calls on lines 13 and 14 belong to the same HMAC computation, so I did not report them separately.

```json
{"claims": [
{"component": "example.com/cbench/deadfn/libb", "file": "codec.go", "lines": [12, 14], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "example.com/cbench/deadfn/libb", "file": "codec.go", "lines": [26, 26], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```