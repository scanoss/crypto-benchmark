The dependencies contain two cryptographic uses, and the application reaches neither. Both are in `cbench-deadfn-libb@1.0.0`, in `codec.js`. I read the source to check the scanner's "unreachable" result.

The entry point is `app/index.js`. It calls only `liba.checksum`. That function calls `codec.checksum` in libb, which is a plain XOR loop with no cryptography.

- **HMAC-SHA-256, `codec.js` line 6:** `sign()` calls `crypto.createHmac('sha256', KEY)`. `liba.sign` wraps `sign()`, but the application never calls `liba.sign`. This use is unreachable.
- **SHA-1, `codec.js` line 18:** `legacyDigest()` calls `crypto.createHash('sha1')`. Nothing in liba or the application calls `legacyDigest`. This use is unreachable.

```json
{"claims": [
{"component": "pkg:npm/cbench-deadfn-libb@1.0.0", "file": "codec.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:npm/cbench-deadfn-libb@1.0.0", "file": "codec.js", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```