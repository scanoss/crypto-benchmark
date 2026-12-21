The inventory lists three cryptographic uses in dependencies. The scanner marks all three unreachable from the application's entry point. I took that reachability from the inventory and did not check the call paths myself.

- **SHA-256 hash**: `index.js` line 4 in `cbench-handler-express-libb@1.0.0`, which is pulled in through `cbench-handler-express-liba`. It calls `crypto.createHash('sha256')`.
- **HMAC-SHA-256**: `index.js` lines 19–20 in `cookie-signature@1.2.2`, which is pulled in through `express@5.3.0`. It calls `crypto.createHmac('sha256', secret)` to sign a cookie value.
- **SHA-1 hash**: `index.js` lines 46–47 in `etag@1.8.1`, which is pulled in through `express@5.3.0`. It calls `crypto.createHash('sha1')`.

None of the three is reachable, so nothing in the dependencies is reached from the entry point. The SHA-1 use in `etag` is the only weak algorithm, and since it is never called it isn't a live risk. None of the three is a post-quantum concern, because hashes and MACs aren't affected by that migration.

```json
{"claims": [
{"component": "pkg:npm/cbench-handler-express-libb@1.0.0", "file": "index.js", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:npm/cookie-signature@1.2.2", "file": "index.js", "lines": [19, 20], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:npm/etag@1.8.1", "file": "index.js", "lines": [46, 47], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```