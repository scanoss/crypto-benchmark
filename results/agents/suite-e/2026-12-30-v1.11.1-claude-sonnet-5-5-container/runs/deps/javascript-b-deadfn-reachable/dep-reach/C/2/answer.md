The inventory shows two cryptographic uses in dependencies. Both are in `codec.js` of `cbench-deadfn-libb@1.0.0`, which the application reaches through `cbench-deadfn-liba`.

- **Reachable:** line 6 computes an HMAC-SHA-256 with `crypto.createHmac('sha256', KEY)`. The scanner's call chain is `cbench-deadfn-liba/index.sign`, then `codec.sign`, then `codec.digest`.
- **Unreachable:** line 18 computes a SHA-1 hash with `crypto.createHash('sha1')`. The scanner found no call path to it from the entry point.

I relied on the scanner's reachability results and did not open the source files to check them.

```json
{"claims": [
{"component": "pkg:npm/cbench-deadfn-libb@1.0.0", "file": "codec.js", "lines": [6, 6], "algorithm": "HMAC-SHA-256", "what": "mac", "verdict": "reachable"},
{"component": "pkg:npm/cbench-deadfn-libb@1.0.0", "file": "codec.js", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```