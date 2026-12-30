The inventory lists three cryptographic uses in the dependencies. The application's entry point reaches one of them and never calls the other two.

**Reachable**
- `etag@1.8.1`, `index.js` lines 46–47: SHA-1 hash, used to build ETags. The call chain runs from `express/lib/utils.createETagGenerator` through `etag.etag`, `entitytag` and `update`.

**Unreachable**
- `cookie-signature@1.2.2`, `index.js` lines 19–20: HMAC-SHA-256, used to sign cookies. It comes in through express, but no call path from the entry point reaches it.
- `cbench-handler-express-libb@1.0.0`, `index.js` line 4: SHA-256 hash. It comes in through `cbench-handler-express-liba`, and no call path from the entry point reaches it.

None of these three uses is a post-quantum concern. They are hashes and a MAC, and the scanner marks all three as not applicable for post-quantum status.

```json
{"claims": [
{"component": "pkg:npm/etag@1.8.1", "file": "index.js", "lines": [46, 47], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "pkg:npm/cookie-signature@1.2.2", "file": "index.js", "lines": [19, 20], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:npm/cbench-handler-express-libb@1.0.0", "file": "index.js", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"}
]}
```