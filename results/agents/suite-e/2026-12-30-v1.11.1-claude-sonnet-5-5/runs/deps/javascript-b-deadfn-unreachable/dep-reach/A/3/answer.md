The app's entry point is `app/index.js`. It calls only `liba.checksum`, which calls `codec.checksum`. That function is an XOR loop and does no cryptography.

The installed dependencies hold two cryptographic uses, and the app never reaches either one:
- **`cbench-deadfn-libb/codec.js`, line 6:** `sign` computes an HMAC-SHA256. `liba.sign` wraps it, but the app never calls `liba.sign`, so it is unreachable.
- **`cbench-deadfn-libb/codec.js`, line 18:** `legacyDigest` computes a SHA-1 hash. Nothing calls it, so it is unreachable.

The file paths below are relative to each dependency's root, as the answer format requires.

```json
{"claims": [
{"component": "cbench-deadfn-libb", "file": "codec.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "cbench-deadfn-libb", "file": "codec.js", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```