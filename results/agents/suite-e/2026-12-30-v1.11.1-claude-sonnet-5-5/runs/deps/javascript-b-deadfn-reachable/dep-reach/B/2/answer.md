The inventory lists two cryptographic uses in the dependencies. Both are in `cbench-deadfn-libb@1.0.0`, which the application gets through `cbench-deadfn-liba`. The scanner reports one as reachable and one as unreachable. I didn't check either call path myself.

**Reachable**
- `codec.js` line 6 computes an HMAC-SHA-256 with `crypto.createHmac('sha256', KEY)`.
- The scanner's call chain is `liba/index.sign` → `libb/codec.sign` → `libb/codec.digest`.

**Unreachable**
- `codec.js` line 18 computes a SHA-1 hash with `crypto.createHash('sha1')`.
- The scanner found no call path from the entry point to it.

Neither use is a post-quantum concern. HMAC-SHA-256 and SHA-1 are symmetric or hash primitives, and the scanner marks both "not applicable". SHA-1 is weak on other grounds, but since nothing calls it, it doesn't affect the application.

```json
{"claims": [
{"component": "pkg:npm/cbench-deadfn-libb@1.0.0", "file": "codec.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "pkg:npm/cbench-deadfn-libb@1.0.0", "file": "codec.js", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```