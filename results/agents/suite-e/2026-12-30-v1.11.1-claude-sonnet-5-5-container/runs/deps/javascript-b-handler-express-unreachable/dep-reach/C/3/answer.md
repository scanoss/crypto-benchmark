The inventory lists three cryptographic uses in dependencies. The scanner marks one as reachable from the entry point and two as unreachable. I did not check the source files myself, so these verdicts are the scanner's.

- **Reachable:** `etag@1.8.1`, `index.js` lines 46–47, SHA-1 hash. Express uses it to generate ETags, through `createETagGenerator`, `etag`, `entitytag` and `update`.
- **Unreachable:** `cookie-signature@1.2.2`, `index.js` lines 19–20, HMAC-SHA-256. It comes in through express, but nothing in the application calls the signing function.
- **Unreachable:** `cbench-handler-express-libb@1.0.0`, `index.js` line 4, SHA-256 hash. It comes in through `cbench-handler-express-liba`, and no call path reaches it.

```json
{"claims": [
{"component": "pkg:npm/etag@1.8.1", "file": "index.js", "lines": [46, 47], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "pkg:npm/cookie-signature@1.2.2", "file": "index.js", "lines": [19, 20], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:npm/cbench-handler-express-libb@1.0.0", "file": "index.js", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"}
]}
```