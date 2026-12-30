The inventory lists three cryptographic uses in dependencies. I took the reachability verdicts from the scanner's output and didn't trace the call paths myself.

- **Reachable:** `cbench-handler-express-libb@1.0.0`, `index.js` line 4. It computes a SHA-256 hash with `crypto.createHash`. The scanner's call chain runs from `cbench-handler-express-liba` `index.fingerprint` to `libb` `index.digest`.
- **Reachable:** `etag@1.8.1`, `index.js` lines 46–47. It computes a SHA-1 hash with `crypto.createHash` to build ETags. The scanner's call chain runs from express `createETagGenerator` through `etag`.
- **Unreachable:** `cookie-signature@1.2.2`, `index.js` lines 19–20. It computes an HMAC-SHA-256 with `crypto.createHmac` to sign cookies. The scanner found no call path to it from the entry point.

All three findings are marked "not applicable" for post-quantum status. Hashes and HMAC are not broken by quantum attacks in the way public-key algorithms are.

```json
{"claims": [
{"component": "pkg:npm/cbench-handler-express-libb@1.0.0", "file": "index.js", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"},
{"component": "pkg:npm/cookie-signature@1.2.2", "file": "index.js", "lines": [19, 20], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:npm/etag@1.8.1", "file": "index.js", "lines": [46, 47], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"}
]}
```