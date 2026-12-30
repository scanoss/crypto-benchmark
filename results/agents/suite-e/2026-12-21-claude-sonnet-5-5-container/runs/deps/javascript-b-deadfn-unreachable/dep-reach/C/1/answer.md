The application's entry point is `app/index.js`. It calls only `liba.checksum`, which calls `codec.checksum` in `cbench-deadfn-libb`. That function is a plain XOR loop and does no cryptography.

The inventory lists two cryptographic uses in the dependencies. Both are in `cbench-deadfn-libb/codec.js`, and neither is reached:
- **Line 6, HMAC-SHA-256:** This is in `sign`. `liba.sign` wraps it, but the application never calls `liba.sign`.
- **Line 18, SHA-1:** This is in `legacyDigest`. Nothing calls it, and `liba` doesn't export or use it.

I read `app/index.js`, `liba/index.js` and `libb/codec.js` to check this. I found no cryptography in any other dependency file.

```json
{"claims": [
{"component": "pkg:npm/cbench-deadfn-libb@1.0.0", "file": "codec.js", "lines": [6, 6], "algorithm": "HMAC-SHA-256", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:npm/cbench-deadfn-libb@1.0.0", "file": "codec.js", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```