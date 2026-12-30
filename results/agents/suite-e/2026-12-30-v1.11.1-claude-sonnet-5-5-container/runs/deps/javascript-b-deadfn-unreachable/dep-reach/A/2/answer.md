The application's entry point is `app/index.js`. It calls only `liba.checksum`, and that calls `codec.checksum` in `cbench-deadfn-libb`. `codec.checksum` is a plain XOR loop with no cryptography.

The installed `codec.js` in `app/node_modules` is identical to the `libb` source. It has two cryptographic uses, and neither is reachable:

- **HMAC-SHA-256** (`codec.js`, line 6): this is inside `sign()`. `liba.sign` wraps `sign()`, but the application never calls `liba.sign`, so no call path reaches it.
- **SHA-1** (`codec.js`, line 18): this is inside `legacyDigest()`. Nothing in the application or in `liba` calls `legacyDigest`, so no call path reaches it.

`cbench-deadfn-liba`'s `index.js` makes no cryptographic calls of its own.

```json
{"claims": [
{"component": "cbench-deadfn-libb", "file": "codec.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "cbench-deadfn-libb", "file": "codec.js", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```