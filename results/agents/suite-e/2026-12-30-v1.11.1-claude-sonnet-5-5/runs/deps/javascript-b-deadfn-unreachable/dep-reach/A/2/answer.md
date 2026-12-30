The application's entry point is `app/index.js`. It calls only `liba.checksum`, which calls `codec.checksum`. That function is a plain XOR and has no cryptography. I read all three source files, `app/index.js`, `liba/index.js` and `libb/codec.js`.

The dependency `cbench-deadfn-libb` has two cryptographic uses in `codec.js`. Neither is reached from the entry point:
- **Line 6:** `sign` computes HMAC-SHA256. `liba.sign` wraps it, but the app never calls `liba.sign`, so it is unreachable.
- **Line 18:** `legacyDigest` computes SHA-1. Nothing calls it, so it is unreachable.

`cbench-deadfn-liba` has no cryptographic calls of its own. I didn't run the code. This result comes from reading the sources.

```json
{"claims": [
{"component": "cbench-deadfn-libb", "file": "codec.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "cbench-deadfn-libb", "file": "codec.js", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```