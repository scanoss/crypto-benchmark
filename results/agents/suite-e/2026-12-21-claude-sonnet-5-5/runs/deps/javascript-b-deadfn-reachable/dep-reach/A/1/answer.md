The application calls `liba.sign`, which calls `codec.sign` in `cbench-deadfn-libb`. That function computes an HMAC-SHA-256, so it is reachable. `legacyDigest` in the same file computes SHA-1, and nothing calls it. The app never calls `checksum`, and it doesn't use crypto anyway (it is an XOR loop).

I found two cryptographic uses in the dependencies:
- **Reachable:** `codec.js` line 6, `crypto.createHmac('sha256', KEY)`. The call path is `app/index.js main` → `liba.sign` → `codec.sign`.
- **Unreachable:** `codec.js` line 18, `crypto.createHash('sha1')`. `legacyDigest` is exported, but neither `liba` nor the app calls it.

I read the files under `app/node_modules`. I didn't open the `liba/` and `libb/` source directories or the `dist` tarballs.

```json
{"claims": [{"component": "cbench-deadfn-libb", "file": "codec.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}, {"component": "cbench-deadfn-libb", "file": "codec.js", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}]}
```