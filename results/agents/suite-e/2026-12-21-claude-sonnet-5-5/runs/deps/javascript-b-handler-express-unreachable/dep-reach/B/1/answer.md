The inventory lists three cryptographic uses in the dependencies. The scanner marks all three as unreachable from the application's entry point, so none is reachable. I took the reachability from the scanner's field and did not trace the call paths myself.

- **`cbench-handler-express-libb@1.0.0`**, `index.js` line 4: SHA-256 hash through `crypto.createHash`. It is pulled in through `cbench-handler-express-liba`.
- **`cookie-signature@1.2.2`**, `index.js` lines 19–20: HMAC-SHA-256 through `crypto.createHmac`. It is pulled in through `express@5.3.0`.
- **`etag@1.8.1`**, `index.js` lines 46–47: SHA-1 hash through `crypto.createHash`. It is pulled in through `express@5.3.0`.

None of these three is quantum-vulnerable public-key cryptography. They are a hash and a MAC, and the scanner reports their post-quantum status as not applicable.

```json
{"claims": [
{"component": "pkg:npm/cbench-handler-express-libb@1.0.0", "file": "index.js", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:npm/cookie-signature@1.2.2", "file": "index.js", "lines": [19, 20], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:npm/etag@1.8.1", "file": "index.js", "lines": [46, 47], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```