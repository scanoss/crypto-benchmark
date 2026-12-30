The inventory lists two cryptographic uses in the dependencies. Both are in `codec.js` of `cbench-deadfn-libb@1.0.0`, which the application gets through `cbench-deadfn-liba`. I took the reachability verdicts from the scanner's inventory. I didn't open the source files or trace the call paths myself.

- **Reachable:** `crypto.createHmac('sha256', KEY)` at line 6 computes an HMAC-SHA-256. The scanner's call chain is `cbench-deadfn-liba/index.sign`, then `cbench-deadfn-libb/codec.sign`, then `codec.digest`.
- **Unreachable:** `crypto.createHash('sha1')` at line 18 computes a SHA-1 hash. The scanner found no call path to it from the entry point.

```json
{"claims": [
{"component": "pkg:npm/cbench-deadfn-libb@1.0.0", "file": "codec.js", "lines": [6, 6], "algorithm": "HMAC-SHA-256", "what": "mac", "verdict": "reachable"},
{"component": "pkg:npm/cbench-deadfn-libb@1.0.0", "file": "codec.js", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```