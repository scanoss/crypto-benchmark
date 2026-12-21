The inventory lists three cryptographic uses in dependencies. Only one is reachable from the application's entry point. I took the reachability from the scanner's call chains and did not trace the code myself.

- **Reachable:** `cbench-handler-express-libb@1.0.0`, `index.js` line 4. It calls `crypto.createHash('sha256')`. The chain is `cbench-handler-express-liba/index.fingerprint`, then `cbench-handler-express-libb/index.digest`.
- **Unreachable:** `cookie-signature@1.2.2`, `index.js` lines 19–20. It computes an HMAC-SHA-256 with `crypto.createHmac`. It comes in through express, but the scanner found no call path from the entry point.
- **Unreachable:** `etag@1.8.1`, `index.js` lines 46–47. It computes a SHA-1 digest with `crypto.createHash('sha1')`. It also comes in through express, and the scanner found no call path from the entry point.

```json
{"claims": [
{"component": "pkg:npm/cbench-handler-express-libb@1.0.0", "file": "index.js", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"},
{"component": "pkg:npm/cookie-signature@1.2.2", "file": "index.js", "lines": [19, 20], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:npm/etag@1.8.1", "file": "index.js", "lines": [46, 47], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```