The inventory finds two cryptographic uses in dependencies. Both are in `codec.js` in `cbench-deadfn-libb@1.0.0`, which the application reaches through `cbench-deadfn-liba@1.0.0`.

- **Reachable:** `codec.js` line 6 calls `crypto.createHmac('sha256', KEY)`, which computes an HMAC-SHA-256. The call chain from the scanner is `liba/index.sign`, then `libb/codec.sign`, then `libb/codec.digest`.
- **Unreachable:** `codec.js` line 18 calls `crypto.createHash('sha1')`, which computes a SHA-1 hash. The scanner found no call path to it from the entry point.

I relied on the scanner's reachability results and did not read the source files myself.

```json
{"claims": [
{"component": "pkg:npm/cbench-deadfn-libb@1.0.0", "file": "codec.js", "lines": [6, 6], "algorithm": "HMAC-SHA-256", "what": "mac", "verdict": "reachable"},
{"component": "pkg:npm/cbench-deadfn-libb@1.0.0", "file": "codec.js", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```