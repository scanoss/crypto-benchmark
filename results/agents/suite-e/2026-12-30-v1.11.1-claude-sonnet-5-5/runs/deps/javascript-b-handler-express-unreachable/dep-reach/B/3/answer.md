The inventory lists three cryptographic uses in dependencies. The application reaches one and never calls the other two.

**Reachable**
- `etag@1.8.1`, `index.js` lines 46–47: SHA-1 hash used to build ETags. The call chain is `express/lib/utils.createETagGenerator`, then `etag.etag`, `etag.entitytag`, and `etag.update`. It comes in through `express@5.3.0`.

**Unreachable**
- `cookie-signature@1.2.2`, `index.js` lines 19–20: HMAC-SHA-256 used to sign cookies. It comes in through `express@5.3.0`. The scanner found no call path to it from the entry point.
- `cbench-handler-express-libb@1.0.0`, `index.js` line 4: SHA-256 hash. It comes in through `cbench-handler-express-liba@1.0.0`. The scanner found no call path to it from the entry point.

All three are hashes or a MAC. None is a public-key algorithm, so none is exposed to a quantum attack on key exchange or signatures.

```json
{"claims": [
{"component": "pkg:npm/etag@1.8.1", "file": "index.js", "lines": [46, 47], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "pkg:npm/cookie-signature@1.2.2", "file": "index.js", "lines": [19, 20], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:npm/cbench-handler-express-libb@1.0.0", "file": "index.js", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"}
]}
```