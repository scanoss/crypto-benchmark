Neither cryptographic use in the dependencies is reachable from the entry point. The scanner reported two uses, and both are in `cbench-deadfn-libb@1.0.0`, in `codec.js`. I read the source to confirm.

- **Entry point:** `app/index.js` calls only `liba.checksum(...)`.
- **Call path:** `liba.checksum` calls `codec.checksum` in `libb`. That function is a plain XOR loop and uses no cryptography.
- **Unreachable HMAC-SHA-256:** `codec.js` line 6 is in `sign`, which calls `crypto.createHmac('sha256', KEY)`. `liba.sign` wraps it, but the app never calls `liba.sign`.
- **Unreachable SHA-1:** `codec.js` line 18 is in `legacyDigest`, which calls `crypto.createHash('sha1')`. Nothing calls it. `liba` doesn't even wrap it.

The scanner labelled both call chains as `codec.digest`, but no such function exists in `codec.js`. The real functions are `sign` and `legacyDigest`. The unreachable verdict is the same either way.

```json
{"claims": [
{"component": "pkg:npm/cbench-deadfn-libb@1.0.0", "file": "codec.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:npm/cbench-deadfn-libb@1.0.0", "file": "codec.js", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```