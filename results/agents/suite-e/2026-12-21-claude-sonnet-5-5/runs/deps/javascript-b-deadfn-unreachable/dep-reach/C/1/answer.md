Neither cryptographic use in the dependencies is reachable from the application's entry point. The application's entry point is `app/index.js`. It calls only `liba.checksum`, which calls `codec.checksum` in `cbench-deadfn-libb`. That function is a plain XOR loop and does no cryptography.

- **`createHmac('sha256', …)`** is at `codec.js` line 6, inside `sign`. `liba.sign` wraps it, but nothing in the application calls `liba.sign`, so it is unreachable.
- **`createHash('sha1')`** is at `codec.js` line 18, inside `legacyDigest`. Nothing calls it, and `liba` doesn't even wrap it, so it is unreachable.

The inventory scanner also marks both findings as unreachable, and the source agrees. I used the file paths relative to the dependency root, as the answer format asks.

```json
{"claims": [
{"component": "pkg:npm/cbench-deadfn-libb@1.0.0", "file": "codec.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:npm/cbench-deadfn-libb@1.0.0", "file": "codec.js", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```