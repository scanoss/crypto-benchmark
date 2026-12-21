The inventory lists three cryptographic uses in dependencies. Only one is reachable from the application's entry point. I took the reachability verdicts from the inventory's call chains and did not re-check them against the source.

- **Reachable:** `cbench-handler-express-libb` hashes data with SHA-256 in `index.js` at line 4. The call path runs from `cbench-handler-express-liba`'s `fingerprint` function to `cbench-handler-express-libb`'s `digest` function.
- **Unreachable:** `cookie-signature@1.2.2` computes an HMAC-SHA-256 in `index.js` at lines 19–20. It is pulled in through express, and no call path from the entry point reaches it.
- **Unreachable:** `etag@1.8.1` computes a SHA-1 hash in `index.js` at lines 46–47. It is also pulled in through express, and no call path from the entry point reaches it.

```json
{"claims": [
{"component": "pkg:npm/cbench-handler-express-libb@1.0.0", "file": "index.js", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"},
{"component": "pkg:npm/cookie-signature@1.2.2", "file": "index.js", "lines": [19, 20], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:npm/etag@1.8.1", "file": "index.js", "lines": [46, 47], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```