The scanner inventory is empty, so I read the source directly. The application's entry point is `main`. It calls only `liba.Checksum`, which calls `libb.Checksum`. That function is a plain XOR loop and uses no cryptography.

The dependency `libb` has two cryptographic uses, and neither is reached from `main`:
- **`libb/codec.go` line 12:** `hmac.New(sha256.New, key)` is HMAC-SHA256, inside `libb.Sign`. `liba.Sign` calls it, but nothing in the application calls `liba.Sign`, so it is unreachable.
- **`libb/codec.go` line 26:** `sha1.Sum(data)` is SHA-1, inside `libb.LegacyDigest`. Nothing calls that function, so it is unreachable.

I made one claim for the HMAC call and one for the SHA-1 call. The `sha256.New` argument on line 12 is part of the same HMAC call, so I didn't claim it separately. No cryptographic use in a dependency is reachable.

```json
{"claims": [
{"component": "example.com/cbench/deadfn/libb", "file": "codec.go", "lines": [12, 12], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "example.com/cbench/deadfn/libb", "file": "codec.go", "lines": [26, 26], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```