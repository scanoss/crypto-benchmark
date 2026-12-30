The inventory lists three cryptographic uses in dependencies. Only one of them is reachable from the application's entry point. I took the reachability verdicts from the scanner and did not check them against the source myself.

- **Reachable:** `etag@1.8.1`, `index.js` lines 46–47, SHA-1 hash. Express uses it to generate ETags. The call chain is `createETagGenerator`, then `etag`, then `entitytag`, then `update`.
- **Unreachable:** `cbench-handler-express-libb@1.0.0`, `index.js` line 4, SHA-256 hash. It comes in through `cbench-handler-express-liba`, and no call path from the entry point reaches it.
- **Unreachable:** `cookie-signature@1.2.2`, `index.js` lines 19–20, HMAC-SHA-256. It comes in through `express`, but the application never calls the signing function.

```json
{"claims": [
{"component": "pkg:npm/etag@1.8.1", "file": "index.js", "lines": [46, 47], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "pkg:npm/cbench-handler-express-libb@1.0.0", "file": "index.js", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:npm/cookie-signature@1.2.2", "file": "index.js", "lines": [19, 20], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}
]}
```