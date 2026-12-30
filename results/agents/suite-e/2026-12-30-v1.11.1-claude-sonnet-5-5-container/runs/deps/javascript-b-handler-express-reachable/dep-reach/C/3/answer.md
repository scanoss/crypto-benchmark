The inventory lists three cryptographic uses in dependencies. Two are reachable from the entry point and one is not. I took the reachability from the scanner's call chains and did not trace the code myself.

- **SHA-256 in `cbench-handler-express-libb@1.0.0`, `index.js` line 4: reachable.** `crypto.createHash('sha256')` is called by `digest`. The call chain runs from `cbench-handler-express-liba`'s `fingerprint` to `digest`.
- **SHA-1 in `etag@1.8.1`, `index.js` lines 46–47: reachable.** `crypto.createHash('sha1')` is used to build ETags. The chain runs from express's `createETagGenerator` into the etag package.
- **HMAC-SHA-256 in `cookie-signature@1.2.2`, `index.js` lines 19–20: unreachable.** `crypto.createHmac('sha256', secret)` signs cookies. The scanner found no call path to it from the entry point.

None of these uses is quantum-vulnerable. The scanner marks all three as not applicable for post-quantum status.

```json
{"claims": [
{"component": "pkg:npm/cbench-handler-express-libb@1.0.0", "file": "index.js", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"},
{"component": "pkg:npm/cookie-signature@1.2.2", "file": "index.js", "lines": [19, 20], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:npm/etag@1.8.1", "file": "index.js", "lines": [46, 47], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"}
]}
```