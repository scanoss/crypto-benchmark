The inventory lists three cryptographic uses in dependencies. One is reachable from the entry point and two are not. I took the reachability values from the scanner's report. I did not check them independently.

**Reachable**
- `cbench-handler-express-libb@1.0.0`, `index.js` line 4: SHA-256 hash through `crypto.createHash`. The call path is `cbench-handler-express-liba/index.fingerprint`, then `cbench-handler-express-libb/index.digest`.

**Unreachable**
- `cookie-signature@1.2.2`, `index.js` lines 19–20: HMAC-SHA-256 through `crypto.createHmac`. It is a dependency of express 5.3.0, and no call path from the entry point reaches it.
- `etag@1.8.1`, `index.js` lines 46–47: SHA-1 hash through `crypto.createHash`. It is also a dependency of express 5.3.0, and no call path from the entry point reaches it.

None of the three uses is public-key cryptography, so none is exposed to a quantum attack on key exchange or signatures.

```json
{"claims": [
{"component": "pkg:npm/cbench-handler-express-libb@1.0.0", "file": "index.js", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"},
{"component": "pkg:npm/cookie-signature@1.2.2", "file": "index.js", "lines": [19, 20], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:npm/etag@1.8.1", "file": "index.js", "lines": [46, 47], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```