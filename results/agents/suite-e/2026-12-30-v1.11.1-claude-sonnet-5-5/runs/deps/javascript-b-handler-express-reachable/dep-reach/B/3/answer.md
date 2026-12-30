The inventory lists three cryptographic uses in the application's dependencies. Two are reachable from the entry point and one is not. I took the reachability from the scanner's call chains and did not check it myself.

**Reachable**
- `cbench-handler-express-libb@1.0.0`, `index.js` line 4: SHA-256 hash through `crypto.createHash`. The call chain is `cbench-handler-express-liba/index.fingerprint`, then `libb/index.digest`.
- `etag@1.8.1`, `index.js` lines 46–47: SHA-1 hash through `crypto.createHash`. The call chain is `express/lib/utils.createETagGenerator`, then `etag/index.etag`, `entitytag` and `update`.

**Unreachable**
- `cookie-signature@1.2.2`, `index.js` lines 19–20: HMAC-SHA-256 through `crypto.createHmac`. It comes in through express, but the scanner found no call path to it from the entry point.

None of the three is a public-key algorithm, so none is exposed to a quantum attacker the way RSA or ECDH would be. The scanner marks all three as not applicable for post-quantum status. SHA-1 in etag is weak against collisions, but it is only used to generate ETags.

```json
{"claims": [
{"component": "pkg:npm/cbench-handler-express-libb@1.0.0", "file": "index.js", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"},
{"component": "pkg:npm/cookie-signature@1.2.2", "file": "index.js", "lines": [19, 20], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:npm/etag@1.8.1", "file": "index.js", "lines": [46, 47], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"}
]}
```