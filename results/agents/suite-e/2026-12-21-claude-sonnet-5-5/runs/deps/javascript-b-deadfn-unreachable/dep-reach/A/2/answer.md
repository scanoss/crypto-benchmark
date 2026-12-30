The app's entry point is `app/index.js`. It calls only `liba.checksum`, which calls `codec.checksum`. That function is a plain XOR loop with no cryptography.

Two cryptographic uses exist in the dependencies, and neither is reached:
- **`cbench-deadfn-libb/codec.js`, line 6:** `sign` computes an HMAC-SHA256. `liba.sign` calls it, but the app never calls `liba.sign`, so it is unreachable.
- **`cbench-deadfn-libb/codec.js`, line 18:** `legacyDigest` computes a SHA-1 hash. Nothing calls it, so it is unreachable.

I read only the three source files, `app/index.js`, `liba/index.js` and `libb/codec.js`. I did not run anything.

```json
{"claims": [{"component": "cbench-deadfn-libb", "file": "codec.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}, {"component": "cbench-deadfn-libb", "file": "codec.js", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}]}
```