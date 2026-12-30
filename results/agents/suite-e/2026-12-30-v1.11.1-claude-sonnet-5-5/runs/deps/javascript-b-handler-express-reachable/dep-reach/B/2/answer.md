The inventory lists three cryptographic uses in dependencies. The application's entry point reaches two of them and never calls the third.

**Reachable**
- `cbench-handler-express-libb@1.0.0`, `index.js` line 4: SHA-256 hash through `crypto.createHash`. The call path is `cbench-handler-express-liba/index.fingerprint`, then `cbench-handler-express-libb/index.digest`.
- `etag@1.8.1`, `index.js` lines 46–47: SHA-1 hash through `crypto.createHash`. It is used to build ETags. The call path is `express/lib/utils.createETagGenerator`, then `etag/index.etag`, `entitytag` and `update`.

**Unreachable**
- `cookie-signature@1.2.2`, `index.js` lines 19–20: HMAC-SHA-256 through `crypto.createHmac`. It comes in through `express@5.3.0`, but no call path from the entry point runs it.

None of the three uses is public-key cryptography, and the scanner marks all three as not applicable for post-quantum status. SHA-1 is a weak hash, but here it only makes ETags.

```json
{"claims": [
{"component": "pkg:npm/cbench-handler-express-libb@1.0.0", "file": "index.js", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"},
{"component": "pkg:npm/cookie-signature@1.2.2", "file": "index.js", "lines": [19, 20], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:npm/etag@1.8.1", "file": "index.js", "lines": [46, 47], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"}
]}
```