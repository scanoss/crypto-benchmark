The inventory lists three cryptographic uses in dependencies. Two are reachable from the entry point and one is not. I took the reachability verdicts from the scanner's call chains and did not check them against source files myself.

**Reachable**
- `cbench-handler-express-libb@1.0.0`, `index.js` line 4: a SHA-256 hash from `crypto.createHash('sha256')`. The call chain is `liba/index.fingerprint` → `libb/index.digest`.
- `etag@1.8.1`, `index.js` lines 46-47: a SHA-1 hash from `crypto.createHash('sha1')`, used to build ETags. The call chain is `express/lib/utils.createETagGenerator` → `etag.etag` → `entitytag` → `update`.

**Unreachable**
- `cookie-signature@1.2.2`, `index.js` lines 19-20: an HMAC-SHA-256 from `crypto.createHmac('sha256', secret)`. It comes in through express, but the scanner found no call path to it from the entry point.

None of the three uses is quantum-vulnerable public-key cryptography. The SHA-1 use is the weakest primitive, and it is reachable.

```json
{"claims": [
{"component": "pkg:npm/cbench-handler-express-libb@1.0.0", "file": "index.js", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"},
{"component": "pkg:npm/cookie-signature@1.2.2", "file": "index.js", "lines": [19, 20], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:npm/etag@1.8.1", "file": "index.js", "lines": [46, 47], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"}
]}
```