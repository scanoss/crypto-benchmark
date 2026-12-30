The inventory lists three cryptographic uses in dependencies. One is reachable from the application's entry point and two are not. I took the reachability values from the scanner's output and did not check them against the source myself.

**Reachable**
- `etag@1.8.1`, `index.js` lines 46–47: a SHA-1 hash. Express calls it through `createETagGenerator`, then `etag`, `entitytag` and `update`.

**Unreachable**
- `cookie-signature@1.2.2`, `index.js` lines 19–20: an HMAC-SHA-256 signature (`createHmac`), pulled in through express. No call path from the entry point reaches it.
- `cbench-handler-express-libb@1.0.0`, `index.js` line 4: a SHA-256 hash (`createHash`), pulled in through `cbench-handler-express-liba`. No call path from the entry point reaches it.

```json
{"claims": [
{"component": "pkg:npm/etag@1.8.1", "file": "index.js", "lines": [46, 47], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "pkg:npm/cookie-signature@1.2.2", "file": "index.js", "lines": [19, 20], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:npm/cbench-handler-express-libb@1.0.0", "file": "index.js", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"}
]}
```