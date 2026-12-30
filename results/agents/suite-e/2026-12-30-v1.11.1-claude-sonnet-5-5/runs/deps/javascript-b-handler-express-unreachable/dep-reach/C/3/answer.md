The inventory lists three cryptographic uses in dependencies. Only one is reachable from the entry point. I took the reachability values from the scanner's report and did not re-check them against the source.

- **Reachable:** `etag@1.8.1`, `index.js` lines 46–47. It computes a SHA-1 hash. The call chain is `express/lib/utils.createETagGenerator`, then `etag.etag`, `entitytag` and `update`. It comes in through `express@5.3.0`.
- **Unreachable:** `cookie-signature@1.2.2`, `index.js` lines 19–20. It computes an HMAC-SHA-256 through `crypto.createHmac`. It also comes in through `express`, but no call path from the entry point reaches it.
- **Unreachable:** `cbench-handler-express-libb@1.0.0`, `index.js` line 4. It computes a SHA-256 hash through `crypto.createHash`. It comes in through `cbench-handler-express-liba`, and no call path from the entry point reaches it.

None of the three is a post-quantum concern. The scanner marks all three as not applicable.

```json
{"claims": [
{"component": "pkg:npm/etag@1.8.1", "file": "index.js", "lines": [46, 47], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "pkg:npm/cookie-signature@1.2.2", "file": "index.js", "lines": [19, 20], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:npm/cbench-handler-express-libb@1.0.0", "file": "index.js", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"}
]}
```