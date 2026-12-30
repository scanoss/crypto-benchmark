The inventory shows three cryptographic uses in dependencies. Two are reachable from the entry point and one is not. I took the reachability verdicts from the scanner's report and did not check them against the source myself.

- **Reachable:** `cbench-handler-express-libb@1.0.0`, `index.js` line 4. It computes a SHA-256 hash with `crypto.createHash`. The call path runs from `cbench-handler-express-liba` `fingerprint` to `libb` `digest`.
- **Reachable:** `etag@1.8.1`, `index.js` lines 46–47. It computes a SHA-1 hash with `crypto.createHash`, used to build ETags. The call path runs from express `createETagGenerator` through `etag`, `entitytag` and `update`.
- **Unreachable:** `cookie-signature@1.2.2`, `index.js` lines 19–20. It computes an HMAC-SHA-256 with `crypto.createHmac` to sign cookies. The scanner found no call path to it from the entry point.

```json
{"claims": [
{"component": "pkg:npm/cbench-handler-express-libb@1.0.0", "file": "index.js", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"},
{"component": "pkg:npm/cookie-signature@1.2.2", "file": "index.js", "lines": [19, 20], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:npm/etag@1.8.1", "file": "index.js", "lines": [46, 47], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"}
]}
```