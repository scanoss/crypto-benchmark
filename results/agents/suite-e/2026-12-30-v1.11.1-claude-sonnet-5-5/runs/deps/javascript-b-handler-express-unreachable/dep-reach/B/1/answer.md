I found three cryptographic uses in the dependencies. The inventory marks one as reachable from the entry point and two as unreachable. I didn't look at the source files themselves. The verdicts come from the scanner's reachability results.

**Reachable**
- `etag@1.8.1`, `index.js` lines 46–47: SHA-1 hash through `crypto.createHash('sha1')`. The call chain is `express/lib/utils.createETagGenerator`, then `etag.etag`, `entitytag` and `update`. It enters through `express@5.3.0`.

**Unreachable**
- `cookie-signature@1.2.2`, `index.js` lines 19–20: HMAC-SHA-256 through `crypto.createHmac`. It comes in through `express`, but no call path from the entry point reaches it.
- `cbench-handler-express-libb@1.0.0`, `index.js` line 4: SHA-256 hash through `crypto.createHash`. It comes in through `cbench-handler-express-liba`, and no call path reaches it.

None of the three uses is public-key cryptography, so none is exposed to a quantum attack through Shor's algorithm. The reachable SHA-1 use is for ETag generation. It is a weak hash, but it isn't one that post-quantum migration targets.

```json
{"claims": [
{"component": "pkg:npm/etag@1.8.1", "file": "index.js", "lines": [46, 47], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "pkg:npm/cookie-signature@1.2.2", "file": "index.js", "lines": [19, 20], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:npm/cbench-handler-express-libb@1.0.0", "file": "index.js", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"}
]}
```