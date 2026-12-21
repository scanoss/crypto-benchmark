I used the scanner's inventory only and did not open the source files or check the call chains myself. It found three cryptographic uses in dependencies, and one is reachable from the entry point.

**Reachable**
- `cbench-handler-express-libb@1.0.0`, `index.js` line 4: SHA-256 hash through `crypto.createHash`. The call path runs from `cbench-handler-express-liba/index.fingerprint` to `cbench-handler-express-libb/index.digest`.

**Unreachable**
- `cookie-signature@1.2.2`, `index.js` lines 19–20: HMAC-SHA-256 through `crypto.createHmac`. It is pulled in through express, but the scanner found no call path to it.
- `etag@1.8.1`, `index.js` lines 46–47: SHA-1 hash through `crypto.createHash`. It is also pulled in through express, with no call path found.

```json
{"claims": [
{"component": "pkg:npm/cbench-handler-express-libb@1.0.0", "file": "index.js", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"},
{"component": "pkg:npm/cookie-signature@1.2.2", "file": "index.js", "lines": [19, 20], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:npm/etag@1.8.1", "file": "index.js", "lines": [46, 47], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```