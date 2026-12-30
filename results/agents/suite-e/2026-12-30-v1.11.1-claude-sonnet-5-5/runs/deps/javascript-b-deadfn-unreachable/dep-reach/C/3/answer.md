Neither of the two cryptographic uses in the dependencies is reachable from the entry point.

The entry point is `app/index.js`. It calls only `liba.checksum`, and that calls `codec.checksum` in `cbench-deadfn-libb`. `checksum` is a plain XOR loop and does no cryptography.

- **HMAC-SHA-256** is in `sign()`, at `codec.js` line 6. `liba.sign` wraps it, but nothing in the application calls `liba.sign`, so it is unreachable.
- **SHA-1** is in `legacyDigest()`, at `codec.js` line 18. It is exported, but nothing calls it, so it is unreachable.

Both are in `cbench-deadfn-libb`, which the application gets through `cbench-deadfn-liba`. The inventory scanner also marks both as unreachable. I confirmed that by reading the source of the application and both dependencies.

```json
{"claims": [
{"component": "pkg:npm/cbench-deadfn-libb@1.0.0", "file": "codec.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:npm/cbench-deadfn-libb@1.0.0", "file": "codec.js", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```