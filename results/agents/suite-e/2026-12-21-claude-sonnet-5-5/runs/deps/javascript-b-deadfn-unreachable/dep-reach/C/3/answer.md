The application's entry point, `app/index.js`, calls only `liba.checksum`. That function calls `codec.checksum` in `cbench-deadfn-libb`, which is a plain XOR loop with no cryptography. Neither cryptographic call in the dependencies is reached.

- **HMAC-SHA-256** (`codec.js` line 6, in `sign`): `liba.sign` wraps it, but the entry point never calls `liba.sign`, so it is unreachable.
- **SHA-1** (`codec.js` line 18, in `legacyDigest`): nothing in the application or in `cbench-deadfn-liba` calls `legacyDigest`, so it is unreachable.

The inventory also lists exactly these two uses and marks both unreachable. I checked the paths by reading the source of `app/index.js`, `cbench-deadfn-liba` and `cbench-deadfn-libb`. The file paths in the claims are relative to `cbench-deadfn-libb`.

```json
{"claims": [
{"component": "pkg:npm/cbench-deadfn-libb@1.0.0", "file": "codec.js", "lines": [6, 6], "algorithm": "HMAC-SHA-256", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:npm/cbench-deadfn-libb@1.0.0", "file": "codec.js", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```