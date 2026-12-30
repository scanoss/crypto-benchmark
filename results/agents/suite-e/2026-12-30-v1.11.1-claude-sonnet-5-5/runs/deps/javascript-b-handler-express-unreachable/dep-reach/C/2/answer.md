The inventory lists three cryptographic uses in dependencies. Only one of them is reachable from the entry point.

- **Reachable:** `etag@1.8.1`, `index.js` lines 46–47, SHA-1. It computes the ETag hash. The call chain is `express/lib/utils.createETagGenerator` → `etag.etag` → `entitytag` → `update`.
- **Unreachable:** `cookie-signature@1.2.2`, `index.js` lines 19–20, HMAC-SHA-256. It signs cookies, and no call path from the entry point reaches it.
- **Unreachable:** `cbench-handler-express-libb@1.0.0`, `index.js` line 4, SHA-256. It's pulled in through `cbench-handler-express-liba`, and no call path reaches it.

I took the reachability verdicts from the scanner's inventory. I didn't open the source files to check them myself.

```json
{"claims": [
{"component": "pkg:npm/etag@1.8.1", "file": "index.js", "lines": [46, 47], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "pkg:npm/cookie-signature@1.2.2", "file": "index.js", "lines": [19, 20], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:npm/cbench-handler-express-libb@1.0.0", "file": "index.js", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"}
]}
```