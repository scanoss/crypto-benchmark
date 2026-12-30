The app calls `liba.sign`, which calls `codec.sign`, which runs HMAC-SHA256 in libb. `legacyDigest` (SHA-1) is never called.

The `cat -n` output ran the files together, so its line numbers restart in the wrong place. The line numbers below are within each file. In `libb/codec.js`, the HMAC call is on line 4 and the SHA-1 call is on line 18. The `libb/codec.js` file is in the `cbench-deadfn-libb` package.

- **Reachable:** `createHmac('sha256', KEY)` in `libb/codec.js`, line 4. The path is `app/index.js` → `liba.sign` → `codec.sign`. This is HMAC-SHA256.
- **Unreachable:** `createHash('sha1')` in `legacyDigest`, line 18. Nothing calls this function.

`checksum` is a plain XOR loop, so it isn't cryptography.

```json
{"claims": [
{"component": "cbench-deadfn-libb", "file": "codec.js", "lines": [4, 4], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "cbench-deadfn-libb", "file": "codec.js", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```