I used the scanner's inventory only. I did not open the source files or check the call chains myself. The inventory lists three cryptographic uses in dependencies. One is reachable from the application's entry point and two are not.

**Reachable**
- `cbench-handler-express-libb@1.0.0`, `index.js` line 4: a SHA-256 hash from `crypto.createHash('sha256')`. The chain is `cbench-handler-express-liba/index.fingerprint`, then `cbench-handler-express-libb/index.digest`.

**Unreachable**
- `cookie-signature@1.2.2`, `index.js` lines 19–20: an HMAC-SHA-256 from `crypto.createHmac`. It comes in through express, and the scanner found no call path to it from the entry point.
- `etag@1.8.1`, `index.js` lines 46–47: a SHA-1 hash from `crypto.createHash('sha1')`. It also comes in through express, and the scanner found no call path to it.

None of the three uses is public-key cryptography, so none is affected by quantum attacks. The scanner marks all three as not applicable for post-quantum status.

```json
{"claims": [
{"component": "pkg:npm/cbench-handler-express-libb@1.0.0", "file": "index.js", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"},
{"component": "pkg:npm/cookie-signature@1.2.2", "file": "index.js", "lines": [19, 20], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:npm/etag@1.8.1", "file": "index.js", "lines": [46, 47], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```