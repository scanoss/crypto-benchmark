The dependencies contain two cryptographic uses, and both are in `cbench-deadfn-libb`'s `codec.js`. The application reaches one of them. A grep of the project for other crypto calls found only these same two lines. The grep also matched a second copy of the file in `libb/`, which I didn't report separately.

- **Reachable:** `codec.js` line 6 computes an HMAC-SHA-256 with `crypto.createHmac`. The call path is `cbench-deadfn-app/index.main`, then `cbench-deadfn-liba/index.sign`, then `cbench-deadfn-libb/codec.sign`, then `codec.digest`.
- **Unreachable:** `codec.js` line 18 computes a SHA-1 hash with `crypto.createHash`. No call path from the application's entry point runs it.

I took the call chain and reachability verdicts from the scanner's inventory. I didn't trace the call paths in the source myself.

```json
{"claims": [
{"component": "pkg:npm/cbench-deadfn-libb@1.0.0", "file": "codec.js", "lines": [6, 6], "algorithm": "HMAC-SHA-256", "what": "mac", "verdict": "reachable"},
{"component": "pkg:npm/cbench-deadfn-libb@1.0.0", "file": "codec.js", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```