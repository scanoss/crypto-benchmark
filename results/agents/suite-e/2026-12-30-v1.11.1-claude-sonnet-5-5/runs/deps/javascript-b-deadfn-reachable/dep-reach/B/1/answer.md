The inventory lists two cryptographic uses in the application's dependencies. Both are in `codec.js` in `cbench-deadfn-libb@1.0.0`, which the application reaches through `cbench-deadfn-liba`. One is reachable from the entry point and one is not.

- **Reachable:** line 6 computes an HMAC-SHA-256 with `crypto.createHmac`. The scanner's call chain is `liba/index.sign`, then `libb/codec.sign`, then `libb/codec.digest`.
- **Unreachable:** line 18 computes a SHA-1 hash with `crypto.createHash`. The scanner found no call path to it from the entry point.

I relied on the scanner's reachability results and did not check them against the source.

```json
{"claims": [
{"component": "pkg:npm/cbench-deadfn-libb@1.0.0", "file": "codec.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "pkg:npm/cbench-deadfn-libb@1.0.0", "file": "codec.js", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```