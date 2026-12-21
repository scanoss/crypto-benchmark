The application's `main` calls only `liba.Checksum`, and that calls `libb.Checksum`, which is a plain XOR loop with no cryptography. Neither `libb.Sign` nor `libb.LegacyDigest` is called from `main`, so every cryptographic use in the dependencies is unreachable. I read the source and traced the calls by hand. I did not run a build or a call-graph tool.

The cryptographic uses are all in `libb/codec.go`:
- **Lines 12–14, HMAC-SHA-256:** `Sign` builds the MAC with `hmac.New(sha256.New, key)`. Only `liba.Sign` calls it, and nothing calls `liba.Sign`.
- **Line 26, SHA-1:** `LegacyDigest` calls `sha1.Sum`. Nothing calls it.

I report the HMAC once, as a MAC. The `sha256.New` passed into it is its hash function, not a separate call. The path is relative to the `libb` dependency root.

```json
{"claims": [
{"component": "example.com/cbench/deadfn/libb", "file": "codec.go", "lines": [12, 14], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "example.com/cbench/deadfn/libb", "file": "codec.go", "lines": [26, 26], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```