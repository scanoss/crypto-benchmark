The inventory lists three cryptographic uses in dependencies. I'm relying on its reachability results and haven't checked the source files myself.

**Reachable**
- `cbench-handler-express-libb@1.0.0`, `index.js` line 4: SHA-256 hash through `crypto.createHash`. The call path is `liba.fingerprint` → `libb.digest`.
- `etag@1.8.1`, `index.js` lines 46–47: SHA-1 hash through `crypto.createHash`. The call path is Express's `createETagGenerator` → `etag` → `entitytag`. SHA-1 here makes ETags (content fingerprints), not a security function.

**Unreachable**
- `cookie-signature@1.2.2`, `index.js` lines 19–20: HMAC-SHA-256 through `crypto.createHmac`. It is a dependency of Express, but the inventory found no call path to it from the entry point.

None of the three uses is public-key cryptography, so none is vulnerable to quantum attack. The two hashes and the HMAC-SHA-256 are not affected by quantum computers in the way RSA or elliptic-curve algorithms are.

```json
{"claims": [
{"component": "pkg:npm/cbench-handler-express-libb@1.0.0", "file": "index.js", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"},
{"component": "pkg:npm/cookie-signature@1.2.2", "file": "index.js", "lines": [19, 20], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:npm/etag@1.8.1", "file": "index.js", "lines": [46, 47], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"}
]}
```