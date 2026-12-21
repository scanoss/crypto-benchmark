The inventory lists three cryptographic uses in the dependencies. The scanner marks all three as unreachable from the application's entry point. I took that reachability from the inventory and did not trace the call paths myself.

- **`cbench-handler-express-libb@1.0.0`, `index.js` line 4:** a SHA-256 hash (`crypto.createHash`). It is pulled in through `cbench-handler-express-liba`.
- **`cookie-signature@1.2.2`, `index.js` lines 19–20:** an HMAC-SHA-256 tag (`crypto.createHmac`). It is pulled in through `express@5.3.0`.
- **`etag@1.8.1`, `index.js` lines 46–47:** a SHA-1 hash (`crypto.createHash`). It is pulled in through `express@5.3.0`.

None of the three uses is reachable. None is a public-key algorithm, so there is no post-quantum exposure in this set. SHA-1 in `etag` is a weak hash, but nothing calls it.

```json
{"claims": [
{"component": "pkg:npm/cbench-handler-express-libb@1.0.0", "file": "index.js", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:npm/cookie-signature@1.2.2", "file": "index.js", "lines": [19, 20], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:npm/etag@1.8.1", "file": "index.js", "lines": [46, 47], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```