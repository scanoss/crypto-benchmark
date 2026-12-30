Neither dependency's cryptography is reachable from the entry point. The app's `main` calls only `liba.Checksum`, which calls `libb.Checksum`, and that function is a plain XOR loop with no cryptography.

I read the source of `liba`, `libb` and the app. I did not build or run anything.

The cryptographic uses inside the dependencies are all in `libb/codec.go`:
- **Lines 12–14, `libb.Sign`:** HMAC-SHA-256 with a hardcoded key. It is unreachable. `liba.Sign` calls it, but nothing in `main` calls `liba.Sign`.
- **Line 26, `libb.LegacyDigest`:** SHA-1 hash. It is unreachable because nothing calls it.

I reported the HMAC as one claim covering lines 12–14. It creates the `hmac.New(sha256.New, key)` object and then feeds it data and reads the tag.

```json
{"claims": [
{"component": "example.com/cbench/deadfn/libb", "file": "codec.go", "lines": [12, 14], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "example.com/cbench/deadfn/libb", "file": "codec.go", "lines": [26, 26], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```