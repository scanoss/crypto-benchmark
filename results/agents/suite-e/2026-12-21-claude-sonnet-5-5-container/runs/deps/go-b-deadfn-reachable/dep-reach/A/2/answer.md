The application's entry point is `app/main.go`. It calls `liba.Sign`, which calls `libb.Sign`. I read the source only and did not build or run anything.

Two cryptographic uses sit inside dependencies, both in `libb/codec.go`:
- **Reachable:** `libb.Sign` (line 12) computes an HMAC-SHA256 with `hmac.New(sha256.New, key)`. The path is `main` → `liba.Sign` → `libb.Sign`.
- **Unreachable:** `libb.LegacyDigest` (line 26) computes SHA-1 with `sha1.Sum`. Nothing calls it, neither `main` nor `liba`.

`libb.Checksum` is a plain XOR loop, not cryptography, so I left it out. `liba.Checksum` just wraps it.

The `sha256.New` passed in on line 12 is only the hash argument to the HMAC, so I counted line 12 as one HMAC use and did not add a separate SHA-256 claim.

```json
{"claims": [
{"component": "example.com/cbench/deadfn/libb", "file": "codec.go", "lines": [12, 12], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "example.com/cbench/deadfn/libb", "file": "codec.go", "lines": [26, 26], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```