The app's entry point is `app/index.js`. It calls only `liba.checksum`, which calls `codec.checksum` in libb. That function is a plain XOR and uses no cryptography.

The dependency code has two cryptographic uses, both in `cbench-deadfn-libb` (`codec.js`):
- **Line 6, `crypto.createHmac('sha256', KEY)` in `sign`:** This is HMAC-SHA-256. `liba.sign` calls it, but nothing in the app calls `liba.sign`, so it is unreachable.
- **Line 18, `crypto.createHash('sha1')` in `legacyDigest`:** This is SHA-1. `legacyDigest` is exported but never called by liba or by the app, so it is unreachable.

I read the files with the file tools. I didn't run the app.

```json
{"claims": [
{"component": "cbench-deadfn-libb", "file": "codec.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "cbench-deadfn-libb", "file": "codec.js", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```