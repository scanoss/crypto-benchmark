The dependencies contain two cryptographic uses, and the application reaches neither.

The entry point `app/index.js` calls only `liba.checksum`. That function calls `codec.checksum` in `cbench-deadfn-libb`, which is a plain XOR loop and uses no cryptography.

Both uses are in `cbench-deadfn-libb@1.0.0`, in `codec.js`. I read the files in `app/node_modules` to confirm the scanner's "unreachable" result.
- **Line 6, HMAC-SHA-256 (`crypto.createHmac`):** this is inside `sign`. `liba.sign` wraps it, but `main` never calls `liba.sign`, so it is unreachable.
- **Line 18, SHA-1 (`crypto.createHash`):** this is inside `legacyDigest`. Neither the application nor `liba` calls it, so it is unreachable.

```json
{"claims": [
{"component": "pkg:npm/cbench-deadfn-libb@1.0.0", "file": "codec.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:npm/cbench-deadfn-libb@1.0.0", "file": "codec.js", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```