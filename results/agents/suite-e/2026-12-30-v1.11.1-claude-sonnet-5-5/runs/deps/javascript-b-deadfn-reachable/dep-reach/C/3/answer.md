The inventory lists two cryptographic uses in dependencies. Both are in `cbench-deadfn-libb@1.0.0`, which the application gets through `cbench-deadfn-liba`. I didn't open the source files, so these verdicts rest on the scanner's reachability analysis.

- **Reachable:** `codec.js` line 6 computes an HMAC-SHA-256 with `crypto.createHmac`. The scanner's call chain is `liba/index.sign`, then `libb/codec.sign`, then `libb/codec.digest`.
- **Unreachable:** `codec.js` line 18 computes a SHA-1 hash with `crypto.createHash`. The scanner found no call path to it from the entry point.

```json
{"claims": [
{"component": "pkg:npm/cbench-deadfn-libb@1.0.0", "file": "codec.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "pkg:npm/cbench-deadfn-libb@1.0.0", "file": "codec.js", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```