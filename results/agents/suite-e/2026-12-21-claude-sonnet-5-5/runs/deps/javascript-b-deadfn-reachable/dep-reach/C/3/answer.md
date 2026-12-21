The inventory shows two cryptographic uses in the dependencies. Both are in `codec.js` in `cbench-deadfn-libb@1.0.0`, which the application reaches through `cbench-deadfn-liba`. I relied on the scanner's reachability and call chains and didn't open the source files myself.

- **Reachable:** `codec.js` line 6 computes an HMAC-SHA-256 with `crypto.createHmac('sha256', KEY)`. The call chain is `app index.main` → `liba index.sign` → `libb codec.sign` → `libb codec.digest`.
- **Unreachable:** `codec.js` line 18 computes a SHA-1 hash with `crypto.createHash('sha1')`. The scanner found no call path to it from the entry point.

```json
{"claims": [
{"component": "pkg:npm/cbench-deadfn-libb@1.0.0", "file": "codec.js", "lines": [6, 6], "algorithm": "HMAC-SHA-256", "what": "mac", "verdict": "reachable"},
{"component": "pkg:npm/cbench-deadfn-libb@1.0.0", "file": "codec.js", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```