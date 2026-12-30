The inventory lists two cryptographic uses in the application's dependencies. The scanner marks both unreachable, so the application never calls either one from its entry point. Both are in `cbench-deadfn-libb@1.0.0`, which the application pulls in through `cbench-deadfn-liba@1.0.0`. They are in `codec.js`:

- **Line 6:** HMAC-SHA-256 via `crypto.createHmac`. It is unreachable.
- **Line 18:** SHA-1 via `crypto.createHash`. It is unreachable.

The inventory's call chain for each is just `cbench-deadfn-libb/codec.digest`, and no path from the entry point leads to it. I took the reachability verdicts from the scanner's output and did not trace the call graph myself. No reachable cryptography turned up in any dependency.

```json
{"claims": [
{"component": "pkg:npm/cbench-deadfn-libb@1.0.0", "file": "codec.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:npm/cbench-deadfn-libb@1.0.0", "file": "codec.js", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```