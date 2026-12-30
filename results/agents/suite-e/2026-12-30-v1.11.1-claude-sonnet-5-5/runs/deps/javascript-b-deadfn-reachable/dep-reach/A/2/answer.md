The application's entry point is `app/index.js`. It calls `liba.sign`, which calls `codec.sign` in `cbench-deadfn-libb`, and that runs an HMAC-SHA256. I found two cryptographic uses in the dependencies, both in `cbench-deadfn-libb/codec.js`:

- **Reachable:** `crypto.createHmac('sha256', KEY)` at line 6, inside `sign`. The call path is `main` → `liba.sign` → `codec.sign`.
- **Unreachable:** `crypto.createHash('sha1')` at line 18, inside `legacyDigest`. It is exported, but neither the application nor `cbench-deadfn-liba` calls it.

`checksum` in `codec.js` is an XOR loop, not cryptography, so I left it out. I read the files by hand and followed the calls myself, without running anything.

```json
{"claims": [
{"component": "cbench-deadfn-libb", "file": "codec.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "cbench-deadfn-libb", "file": "codec.js", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```