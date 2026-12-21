The app's entry point is `app/index.js`. It calls only `liba.checksum`, and that calls `codec.checksum` in `cbench-deadfn-libb`. `checksum` is an XOR loop, so it involves no cryptography.

Both cryptographic uses are in `cbench-deadfn-libb/codec.js`, and the app never reaches either one:
- **Lines 6, HMAC-SHA-256:** `crypto.createHmac('sha256', KEY)` is in `sign`. `liba.sign` wraps it, but the app never calls `liba.sign`, so it is unreachable.
- **Line 18, SHA-1:** `crypto.createHash('sha1')` is in `legacyDigest`. Nothing calls `legacyDigest`, because `liba` doesn't even use it. It is unreachable.

I found no cryptographic use in `cbench-deadfn-liba` or in the app. I read these files through the file tools and did not run the app.

```json
{"claims": [
{"component": "cbench-deadfn-libb", "file": "codec.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "cbench-deadfn-libb", "file": "codec.js", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```