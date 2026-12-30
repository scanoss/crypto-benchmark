The application's entry point is `app/index.js`. It calls only `liba.checksum`, which calls `codec.checksum`. That function is a plain XOR loop and does no cryptography. I confirmed this by reading the three source files. The scanner's findings in the inventory agree with it.

Both cryptographic uses are in `cbench-deadfn-libb`, in `codec.js`, and neither is reached:
- **Line 6, HMAC-SHA-256:** `sign` calls `crypto.createHmac`. `liba.sign` wraps `sign`, but the application never calls `liba.sign`.
- **Line 18, SHA-1:** `legacyDigest` calls `crypto.createHash('sha1')`. It is exported, but nothing calls it.

```json
{"claims": [
{"component": "pkg:npm/cbench-deadfn-libb@1.0.0", "file": "codec.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:npm/cbench-deadfn-libb@1.0.0", "file": "codec.js", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```