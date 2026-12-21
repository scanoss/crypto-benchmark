The application never reaches any of the cryptography in its dependencies. I found two cryptographic uses, both in `cbench-deadfn-libb`, and both are unreachable.

The entry point, `app/index.js`, calls only `liba.checksum`. That function calls `codec.checksum` in `cbench-deadfn-libb`, which is a plain XOR loop with no cryptography.

- **`codec.js` line 6, HMAC-SHA-256 in `sign`:** `liba.sign` wraps this function, but the application never calls `liba.sign`.
- **`codec.js` line 18, SHA-1 in `legacyDigest`:** nothing calls this function at all.

The inventory scanner also marks both findings as unreachable. I confirmed the call paths by reading `app/index.js`, `cbench-deadfn-liba/index.js` and `cbench-deadfn-libb/codec.js`. A search found no other `crypto` use in the installed packages.

```json
{"claims": [
{"component": "pkg:npm/cbench-deadfn-libb@1.0.0", "file": "codec.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:npm/cbench-deadfn-libb@1.0.0", "file": "codec.js", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```