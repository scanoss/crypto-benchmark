The application's entry point is `app/index.js`. It calls only `liba.checksum`, which calls `codec.checksum` in `cbench-deadfn-libb`. That function is a plain XOR loop and uses no cryptography.

The only two cryptographic uses in the dependencies are both in `cbench-deadfn-libb/codec.js`:
- **Line 6, `sign`:** this is HMAC-SHA256. The entry point never calls `liba.sign`, so no call path reaches it. It is unreachable.
- **Line 18, `legacyDigest`:** this is SHA-1. `liba` doesn't re-export it and nothing calls it. It is unreachable.

`cbench-deadfn-liba/index.js` has no cryptographic calls of its own. Its `sign` only delegates to the `libb` function.

```json
{"claims": [
{"component": "cbench-deadfn-libb", "file": "codec.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "cbench-deadfn-libb", "file": "codec.js", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```