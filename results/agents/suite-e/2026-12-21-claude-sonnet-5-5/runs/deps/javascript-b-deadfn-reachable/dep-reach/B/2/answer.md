The inventory lists two cryptographic uses in dependencies. The application's entry point reaches one of them and never calls the other.

- **Reachable:** `codec.js` line 6 in `cbench-deadfn-libb@1.0.0` computes an HMAC-SHA-256 with `crypto.createHmac`. The call chain is `cbench-deadfn-app/index.main`, then `cbench-deadfn-liba/index.sign`, then `cbench-deadfn-libb/codec.sign`, then `codec.digest`.
- **Unreachable:** `codec.js` line 18 in the same package computes a SHA-1 hash with `crypto.createHash`. No call path from the entry point reaches it. The only chain the inventory records for it starts and ends at `codec.digest`.

```json
{"claims": [
{"component": "pkg:npm/cbench-deadfn-libb@1.0.0", "file": "codec.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "pkg:npm/cbench-deadfn-libb@1.0.0", "file": "codec.js", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```