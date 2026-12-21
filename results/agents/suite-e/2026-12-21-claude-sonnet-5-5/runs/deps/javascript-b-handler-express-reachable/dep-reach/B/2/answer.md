The inventory lists three cryptographic uses in the application's dependencies. One is reachable from the entry point and two are not. This is based on the scanner's reachability results. I did not trace the call paths myself.

**Reachable**
- `cbench-handler-express-libb@1.0.0`, `index.js` line 4: SHA-256 hash through `crypto.createHash`. The call chain is `cbench-handler-express-liba/index.fingerprint` → `cbench-handler-express-libb/index.digest`, entered through a framework entry.

**Unreachable**
- `cookie-signature@1.2.2`, `index.js` lines 19–20: HMAC-SHA-256 through `crypto.createHmac`. It is a transitive dependency via express.
- `etag@1.8.1`, `index.js` lines 46–47: SHA-1 hash through `crypto.createHash`. It is a transitive dependency via express.

All three uses are hashes or MACs, so none is exposed to a quantum attack on public-key cryptography. SHA-1 is a weak hash, but its use in etag is unreachable here.

```json
{"claims": [
{"component": "pkg:npm/cbench-handler-express-libb@1.0.0", "file": "index.js", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"},
{"component": "pkg:npm/cookie-signature@1.2.2", "file": "index.js", "lines": [19, 20], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:npm/etag@1.8.1", "file": "index.js", "lines": [46, 47], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```