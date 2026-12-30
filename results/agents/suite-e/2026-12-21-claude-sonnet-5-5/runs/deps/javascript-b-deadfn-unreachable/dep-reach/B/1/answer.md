The inventory lists two cryptographic uses in the dependencies. Both are in `codec.js` of `cbench-deadfn-libb@1.0.0`, which the application pulls in through `cbench-deadfn-liba@1.0.0`. The scanner marks both as unreachable, and I found no reachable use. I did not check the call paths myself beyond the call chains the inventory gives.

- **Lines 6–6, HMAC-SHA-256:** `crypto.createHmac('sha256', KEY)` computes a MAC. It is only called from `codec.digest`, and no path from the entry point runs it.
- **Lines 18–18, SHA-1:** `crypto.createHash('sha1')` computes a hash. It sits in the same `codec.digest` function and is also never reached.

```json
{"claims": [
{"component": "pkg:npm/cbench-deadfn-libb@1.0.0", "file": "codec.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:npm/cbench-deadfn-libb@1.0.0", "file": "codec.js", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```