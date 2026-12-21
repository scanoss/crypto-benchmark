The inventory lists two cryptographic uses in the dependencies. Both are in `cbench-deadfn-libb@1.0.0`, which the app reaches through `cbench-deadfn-liba`. One is reachable from the entry point and one is not.

- **Reachable:** `codec.js` line 6 computes an HMAC-SHA-256 with `crypto.createHmac`. The call path is `index.main`, then liba's `index.sign`, then libb's `codec.sign`, then `codec.digest`.
- **Unreachable:** `codec.js` line 18 computes a SHA-1 hash with `crypto.createHash`. No call path from the entry point leads to it. The scanner shows only `codec.digest` as its chain.

I took both verdicts from the scanner's reachability data. I didn't open the source files.

```json
{"claims": [
{"component": "pkg:npm/cbench-deadfn-libb@1.0.0", "file": "codec.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "pkg:npm/cbench-deadfn-libb@1.0.0", "file": "codec.js", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```