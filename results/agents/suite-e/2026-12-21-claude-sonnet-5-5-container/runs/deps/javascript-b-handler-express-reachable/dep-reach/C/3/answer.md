The inventory lists three cryptographic uses in dependencies. The scanner marks one reachable and two unreachable. I took those reachability labels from the inventory as given and didn't check them against the source.

- **Reachable:** `cbench-handler-express-libb@1.0.0`, `index.js` line 4. It computes a SHA-256 hash with `crypto.createHash`. The call chain is `cbench-handler-express-liba/index.fingerprint`, then `cbench-handler-express-libb/index.digest`. The scanner reports a framework entry point.
- **Unreachable:** `cookie-signature@1.2.2`, `index.js` lines 19–20. It computes an HMAC-SHA-256 with `crypto.createHmac`. It comes in through `express@5.3.0`, and no call path from the entry point reaches it.
- **Unreachable:** `etag@1.8.1`, `index.js` lines 46–47. It computes a SHA-1 hash with `crypto.createHash`. It also comes in through `express@5.3.0`, and no call path reaches it.

None of the three is a public-key algorithm, so none is affected by quantum attacks on public-key cryptography. SHA-1 is weak for collision resistance, but the only use of it is unreachable.

```json
{"claims": [
{"component": "pkg:npm/cbench-handler-express-libb@1.0.0", "file": "index.js", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"},
{"component": "pkg:npm/cookie-signature@1.2.2", "file": "index.js", "lines": [19, 20], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:npm/etag@1.8.1", "file": "index.js", "lines": [46, 47], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```