I took both findings from the scanner's inventory and didn't open the source files myself. The inventory lists two cryptographic uses in dependencies, both in `cbench-deadfn-libb@1.0.0`. That package is a transitive dependency, reached through `cbench-deadfn-liba@1.0.0`.

- **Reachable:** `codec.js` line 6 computes an HMAC-SHA-256 with `crypto.createHmac`. The call path is `cbench-deadfn-app/index.main`, then `cbench-deadfn-liba/index.sign`, then `cbench-deadfn-libb/codec.sign`, then `codec.digest`.
- **Unreachable:** `codec.js` line 18 computes a SHA-1 hash with `crypto.createHash`. The scanner found no call path to it from the entry point.

```json
{"claims": [
{"component": "pkg:npm/cbench-deadfn-libb@1.0.0", "file": "codec.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "pkg:npm/cbench-deadfn-libb@1.0.0", "file": "codec.js", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```