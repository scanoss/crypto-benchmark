The application's entry point, `app/index.js`, reaches none of the dependency cryptography. It has two uses, and both are unreachable.

`app/index.js` only calls `liba.checksum`. That calls `codec.checksum` in `cbench-deadfn-libb`, which is a plain XOR loop with no cryptography.

- **HMAC-SHA-256:** `codec.js` line 6 is in `sign()`. `liba.sign` calls it, but nothing in the application calls `liba.sign`.
- **SHA-1:** `codec.js` line 18 is in `legacyDigest()`. Nothing calls it, and `liba` doesn't even re-export it.

I read the source files directly to check the scanner's "unreachable" result. I didn't run the application.

```json
{"claims": [
{"component": "pkg:npm/cbench-deadfn-libb@1.0.0", "file": "codec.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:npm/cbench-deadfn-libb@1.0.0", "file": "codec.js", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```