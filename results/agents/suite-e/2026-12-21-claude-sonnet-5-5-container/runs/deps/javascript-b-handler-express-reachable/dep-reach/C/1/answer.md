The inventory lists three cryptographic uses in the dependencies. I took the reachability verdicts from the scanner's output and didn't check them against the source myself.

- **Reachable:** `cbench-handler-express-libb@1.0.0`, `index.js` line 4, SHA-256 through `crypto.createHash`. The call chain is `cbench-handler-express-liba/index.fingerprint`, then `cbench-handler-express-libb/index.digest`. The scanner marks it as a framework entry.
- **Unreachable:** `cookie-signature@1.2.2`, `index.js` lines 19–20, HMAC-SHA-256 through `crypto.createHmac`. It comes in through express 5.3.0, and no call path from the entry point reaches it.
- **Unreachable:** `etag@1.8.1`, `index.js` lines 46–47, SHA-1 through `crypto.createHash`. It also comes in through express 5.3.0, and no call path reaches it.

None of the three is a post-quantum concern. They are hashes and a MAC, and the scanner marks all three as not applicable.

```json
{"claims": [
{"component": "pkg:npm/cbench-handler-express-libb@1.0.0", "file": "index.js", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"},
{"component": "pkg:npm/cookie-signature@1.2.2", "file": "index.js", "lines": [19, 20], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:npm/etag@1.8.1", "file": "index.js", "lines": [46, 47], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```