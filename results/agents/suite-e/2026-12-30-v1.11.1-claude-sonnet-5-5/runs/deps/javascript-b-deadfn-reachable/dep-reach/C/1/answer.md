The inventory lists two uses in dependencies, both in `codec.js` of `cbench-deadfn-libb@1.0.0`. That package is pulled in through `cbench-deadfn-liba`. I relied on the scanner's reachability results and did not open the source files myself.

- **Reachable:** `codec.js` line 6 calls `crypto.createHmac('sha256', KEY)`, an HMAC-SHA-256. The call chain from the application is `liba/index.sign`, then `libb/codec.sign`, then `libb/codec.digest`.
- **Unreachable:** `codec.js` line 18 calls `crypto.createHash('sha1')`, a SHA-1 hash. The scanner found no call path to it from the entry point.

```json
{"claims": [
{"component": "pkg:npm/cbench-deadfn-libb@1.0.0", "file": "codec.js", "lines": [6, 6], "algorithm": "HMAC-SHA-256", "what": "mac", "verdict": "reachable"},
{"component": "pkg:npm/cbench-deadfn-libb@1.0.0", "file": "codec.js", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```