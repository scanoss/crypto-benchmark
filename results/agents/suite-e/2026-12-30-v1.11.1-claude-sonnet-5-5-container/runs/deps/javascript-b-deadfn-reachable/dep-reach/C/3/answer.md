The inventory lists two cryptographic uses in dependencies, both in `codec.js` of `cbench-deadfn-libb@1.0.0`. That package is pulled in through `cbench-deadfn-liba`. I didn't open the source myself, so both verdicts rely on the scanner's reachability results.

- **Reachable:** HMAC-SHA-256 at line 6, `crypto.createHmac('sha256', KEY)`. The scanner's call chain is `cbench-deadfn-liba/index.sign`, then `cbench-deadfn-libb/codec.sign`, then `codec.digest`.
- **Unreachable:** SHA-1 at line 18, `crypto.createHash('sha1')`. The scanner found no call path to it from the entry point.

```json
{"claims": [
{"component": "pkg:npm/cbench-deadfn-libb@1.0.0", "file": "codec.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "pkg:npm/cbench-deadfn-libb@1.0.0", "file": "codec.js", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```