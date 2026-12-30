Two uses of cryptography turned up in the dependencies. The application reaches one and never calls the other.

- **Reachable:** `codec.js` line 6 in `cbench-deadfn-libb@1.0.0` computes an HMAC-SHA-256 with `crypto.createHmac`. The call path is `cbench-deadfn-liba/index.sign`, then `cbench-deadfn-libb/codec.sign`, then `codec.digest`.
- **Unreachable:** `codec.js` line 18 in the same package computes a SHA-1 hash with `crypto.createHash`. The inventory shows no call path to it from the entry point.

Neither use is a public-key algorithm, so neither is a post-quantum concern. SHA-1 is weak for collision resistance, but it is dead code here.

```json
{"claims": [
{"component": "pkg:npm/cbench-deadfn-libb@1.0.0", "file": "codec.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "pkg:npm/cbench-deadfn-libb@1.0.0", "file": "codec.js", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```