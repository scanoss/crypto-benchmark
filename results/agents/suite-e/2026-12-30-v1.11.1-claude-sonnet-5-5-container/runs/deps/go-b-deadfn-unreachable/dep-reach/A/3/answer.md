The application's entry point reaches none of the dependency cryptography. The only call path is `main` → `liba.Checksum` → `libb.Checksum`, and that function is a plain XOR loop. The XOR is not cryptographic.

The dependencies are `liba` and `libb`, and `libb/codec.go` holds the crypto calls. I read the source only and didn't build or run anything.

Two of those calls are in `libb.Sign`:
- **`hmac.New(sha256.New, key)` (line 34):** this is HMAC-SHA-256. It is unreachable. `liba.Sign` calls `libb.Sign`, but nothing calls `liba.Sign`.
- **`sha256.New` (line 34):** it is passed to `hmac.New` on the same line, so I report it once, as part of the HMAC call, not as a separate hash claim.

The third call is in `libb.LegacyDigest`:
- **`sha1.Sum(data)` (line 48):** this is SHA-1. It is unreachable, because nothing calls `LegacyDigest`.

```json
{"claims": [
{"component": "example.com/cbench/deadfn/libb", "file": "codec.go", "lines": [34, 34], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "example.com/cbench/deadfn/libb", "file": "codec.go", "lines": [48, 48], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```