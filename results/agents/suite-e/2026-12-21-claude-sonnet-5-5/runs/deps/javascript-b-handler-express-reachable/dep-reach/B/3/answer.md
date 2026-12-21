The inventory lists three cryptographic uses in the dependencies. One is reachable from the application's entry point and two are not. I took the reachability from the scanner's call-chain analysis. I didn't check it against the source myself.

**Reachable**
- `cbench-handler-express-libb@1.0.0`, `index.js` line 4: SHA-256 hash through `crypto.createHash`. The call chain is `cbench-handler-express-liba/index.fingerprint`, then `cbench-handler-express-libb/index.digest`. The scanner marks the entry as a framework entry.

**Unreachable**
- `cookie-signature@1.2.2`, `index.js` lines 19–20: HMAC-SHA-256 through `crypto.createHmac`. It comes in through express 5.3.0.
- `etag@1.8.1`, `index.js` lines 46–47: SHA-1 hash through `crypto.createHash`. It also comes in through express 5.3.0.

None of the three is a public-key algorithm, so none is vulnerable to quantum attack in the way RSA or ECDSA would be. The scanner reports all three as not applicable for post-quantum status.

```json
{"claims": [
{"component": "pkg:npm/cbench-handler-express-libb@1.0.0", "file": "index.js", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"},
{"component": "pkg:npm/cookie-signature@1.2.2", "file": "index.js", "lines": [19, 20], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:npm/etag@1.8.1", "file": "index.js", "lines": [46, 47], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```