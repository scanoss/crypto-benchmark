The application has two cryptographic uses in its dependencies. Both are in `cbench-deadfn-libb`, and one is reachable and one is not.

- **Reachable:** `app/index.js` calls `liba.sign`. That calls `codec.sign` in `cbench-deadfn-libb/codec.js`, which runs `crypto.createHmac('sha256', KEY)` at line 6. This is an HMAC-SHA-256.
- **Unreachable:** `legacyDigest` in the same file runs `crypto.createHash('sha1')` at line 18. It is exported, but nothing in `liba` or the application calls it, so no call path from the entry point reaches this SHA-1 hash.

`liba` itself has no cryptographic calls of its own; it only forwards to `libb`. `checksum` is a plain XOR, not cryptography. I read the copies installed under `app/node_modules`.

```json
{"claims": [
{"component": "cbench-deadfn-libb", "file": "codec.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "cbench-deadfn-libb", "file": "codec.js", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```