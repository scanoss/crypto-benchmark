The inventory lists three cryptographic uses in dependencies. The application's entry point reaches two of them. It never calls the third.

**Reachable**
- `cbench-handler-express-libb@1.0.0`, `index.js` line 4: a SHA-256 hash from `crypto.createHash`. The call path is `cbench-handler-express-liba` `fingerprint`, then `cbench-handler-express-libb` `digest`.
- `etag@1.8.1`, `index.js` lines 46–47: a SHA-1 hash from `crypto.createHash`. The call path is `express` `createETagGenerator`, then `etag` `etag`, `entitytag` and `update`. SHA-1 is weak against collisions. Here it only builds ETag values.

**Unreachable**
- `cookie-signature@1.2.2`, `index.js` lines 19–20: an HMAC-SHA-256 from `crypto.createHmac`. It comes in through `express@5.3.0`, but no call path from the entry point runs it.

None of the three uses is public-key cryptography, so none is exposed to a quantum attacker the way RSA or ECDH would be. The scanner marks all three as not applicable for post-quantum status.

```json
{"claims": [
{"component": "pkg:npm/cbench-handler-express-libb@1.0.0", "file": "index.js", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"},
{"component": "pkg:npm/cookie-signature@1.2.2", "file": "index.js", "lines": [19, 20], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:npm/etag@1.8.1", "file": "index.js", "lines": [46, 47], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"}
]}
```