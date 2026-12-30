The application's entry point is `main` in `app/main.go`. It calls only `liba.Checksum`, which calls `libb.Checksum`. That function is a plain XOR loop with no cryptography.

The dependency `libb` (`codec.go`) contains three cryptographic uses, and the application reaches none of them:
- **HMAC-SHA-256 in `libb.Sign` (line 12):** `main` never calls `liba.Sign`, which wraps it, so it is unreachable. The `hmac.New(sha256.New, key)` call is a single use. I report it as HMAC, mac.
- **SHA-256 hashing:** `sha256.New` is passed to `hmac.New` on line 12 rather than called, so I count it as part of the HMAC claim and report no separate claim.
- **SHA-1 in `libb.LegacyDigest` (line 26):** nothing calls this function, so it is unreachable.

I could not run commands in this environment. I traced the call paths by reading the source files.

```json
{"claims": [
{"component": "example.com/cbench/deadfn/libb", "file": "codec.go", "lines": [12, 12], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "example.com/cbench/deadfn/libb", "file": "codec.go", "lines": [26, 26], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```