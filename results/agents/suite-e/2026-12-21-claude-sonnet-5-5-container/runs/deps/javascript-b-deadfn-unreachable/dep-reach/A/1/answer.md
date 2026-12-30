The application's entry point is `app/index.js`. It calls `liba.checksum`, which calls `codec.checksum` in `cbench-deadfn-libb`. That function is a plain XOR loop and does no cryptography.

Two cryptographic uses exist in the dependencies, both in `cbench-deadfn-libb/codec.js`, and neither is reached:
- **Lines 6–6, HMAC-SHA-256 (`createHmac`):** this is inside `sign`. `liba.sign` wraps it, but the application never calls `liba.sign`, so no call path reaches it.
- **Lines 18–18, SHA-1 (`createHash`):** this is inside `legacyDigest`. Nothing in `liba` or the application calls it.

`cbench-deadfn-liba` has no cryptography of its own. The installed copy of `codec.js` is identical to the source copy in `libb/`.

```json
{"claims": [
{"component": "cbench-deadfn-libb", "file": "codec.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "cbench-deadfn-libb", "file": "codec.js", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```