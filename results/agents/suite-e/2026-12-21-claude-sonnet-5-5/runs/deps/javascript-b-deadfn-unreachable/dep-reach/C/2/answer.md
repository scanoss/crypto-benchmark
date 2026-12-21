The app's entry point is `app/index.js`. It calls only `liba.checksum`, which calls `codec.checksum`. That function is a plain XOR loop with no cryptography.

Both cryptographic uses are in `cbench-deadfn-libb`, in `codec.js`. Neither is reachable:

- **Line 6, HMAC-SHA-256:** this is inside `sign`. `liba.sign` calls it, but the entry point never calls `liba.sign`, so no call path reaches it.
- **Line 18, SHA-1:** this is inside `legacyDigest`. Nothing in `liba` or the application calls it.

No cryptography in the dependencies is reachable from the entry point.

```json
{"claims": [
{"component": "pkg:npm/cbench-deadfn-libb@1.0.0", "file": "codec.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:npm/cbench-deadfn-libb@1.0.0", "file": "codec.js", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```