I found two cryptographic uses in the dependencies. Both are in `cbench-deadfn-libb`, in `codec.js`. One is reachable from the entry point and one is not.

The entry point is `app/index.js`. It calls only `liba.checksum`, and that calls `codec.checksum` in `libb`. `checksum` is a plain XOR loop with no cryptography.

- **Unreachable:** `codec.sign` (line 6) computes an HMAC-SHA256. `liba.sign` wraps it, but the app never calls `liba.sign`. This is the `createHmac` call.
- **Unreachable:** `legacyDigest` (line 18) computes a SHA-1 hash. It is exported but nothing calls it. This is the `createHash` call.

Because `checksum` has no cryptography, no cryptographic call in the dependencies is reachable.

```json
{"claims": [
{"component": "cbench-deadfn-libb", "file": "codec.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "cbench-deadfn-libb", "file": "codec.js", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```