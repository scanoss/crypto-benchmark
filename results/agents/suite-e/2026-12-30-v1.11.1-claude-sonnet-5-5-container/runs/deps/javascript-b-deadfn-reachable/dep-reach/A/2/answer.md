Only one of the two cryptographic uses in the dependencies is reachable from the entry point. I read the sources directly, because `node_modules` isn't installed.

The call path is `app/index.js` → `liba.sign` → `codec.sign` (in `cbench-deadfn-libb`) → `crypto.createHmac('sha256', ...)`.

- **Reachable:** `codec.sign` in `cbench-deadfn-libb` computes an HMAC-SHA-256, at `codec.js` line 6. The application calls `liba.sign`, which calls it.
- **Unreachable:** `legacyDigest` in `cbench-deadfn-libb` computes a SHA-1 hash, at `codec.js` line 18. Nothing calls it. `liba` only wraps `sign` and `checksum`, and `checksum` is a plain XOR that does no cryptography.

`cbench-deadfn-liba` itself contains no cryptographic calls.

```json
{"claims": [
{"component": "cbench-deadfn-libb", "file": "codec.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "cbench-deadfn-libb", "file": "codec.js", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```