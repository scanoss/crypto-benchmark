The inventory lists two cryptographic uses in the dependencies. Both are in `cbench-deadfn-libb@1.0.0`, which the application pulls in through `cbench-deadfn-liba`. One is reachable from the entry point and one is not.

- **Reachable:** `codec.js` line 6 computes an HMAC-SHA-256 with `crypto.createHmac`. The call path is `cbench-deadfn-app/index.main`, then `cbench-deadfn-liba/index.sign`, then `cbench-deadfn-libb/codec.sign`, then `codec.digest`.
- **Unreachable:** `codec.js` line 18 computes a SHA-1 hash with `crypto.createHash`. The inventory shows no call path to it from the entry point.

Neither use is a post-quantum concern. The scanner marks both "not applicable", because a hash and a MAC aren't public-key algorithms. SHA-1 is a weak hash for other reasons, but it is never called here.

```json
{"claims": [
{"component": "pkg:npm/cbench-deadfn-libb@1.0.0", "file": "codec.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "pkg:npm/cbench-deadfn-libb@1.0.0", "file": "codec.js", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```