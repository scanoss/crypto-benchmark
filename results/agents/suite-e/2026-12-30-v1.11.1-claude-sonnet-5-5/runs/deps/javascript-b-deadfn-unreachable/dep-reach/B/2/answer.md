The inventory lists two cryptographic uses in the application's dependencies. Both are in `cbench-deadfn-libb@1.0.0`, which is reached through `cbench-deadfn-liba@1.0.0`. The scanner marks both as unreachable, so no call path from the entry point runs them. I took the reachability from the scanner's field and did not trace the call paths myself.

- **`codec.js` line 6:** HMAC-SHA-256, a MAC computed with `crypto.createHmac`. It is unreachable.
- **`codec.js` line 18:** SHA-1, a hash computed with `crypto.createHash`. It is unreachable.

The inventory shows no reachable cryptography in the dependencies.

```json
{"claims": [
{"component": "pkg:npm/cbench-deadfn-libb@1.0.0", "file": "codec.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:npm/cbench-deadfn-libb@1.0.0", "file": "codec.js", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```