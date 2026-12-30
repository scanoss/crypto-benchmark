The inventory lists three cryptographic uses in dependencies. Two are reachable from the application's entry point and one is not. I took the reachability from the scanner's call chains and did not trace the paths myself.

**Reachable**
- `cbench-handler-express-libb@1.0.0`, `index.js` line 4: SHA-256 hash through `crypto.createHash`. The call chain is `liba.fingerprint` → `libb.digest`.
- `etag@1.8.1`, `index.js` lines 46-47: SHA-1 hash through `crypto.createHash`. Express builds its ETag generator in `createETagGenerator`, which calls `etag`'s `entitytag` and then its `update`.

**Unreachable**
- `cookie-signature@1.2.2`, `index.js` lines 19-20: HMAC-SHA-256 through `crypto.createHmac`. It is a dependency of Express, but the scanner found no call path to it from the entry point.

```json
{"claims": [
{"component": "pkg:npm/cbench-handler-express-libb@1.0.0", "file": "index.js", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"},
{"component": "pkg:npm/etag@1.8.1", "file": "index.js", "lines": [46, 47], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "pkg:npm/cookie-signature@1.2.2", "file": "index.js", "lines": [19, 20], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}
]}
```