The inventory lists one cryptographic use in the dependencies, and the application reaches it from its entry point.

- **Reachable:** `cbench-depth3-libc@1.0.0`, in `index.js` at line 6, calls `crypto.createHmac('sha256', KEY)` to compute an HMAC-SHA-256 tag. The call path is `index.main`, then `index.run`, then `cbench-depth3-liba` `seal`, then `cbench-depth3-libb` `seal`, then `cbench-depth3-libc` `mac`, then `digest`. HMAC-SHA-256 is a symmetric primitive, so the scanner marks it not applicable for post-quantum migration.
- **Unreachable:** The inventory shows no cryptographic use that the application never calls.

```json
{"claims": [{"component": "pkg:npm/cbench-depth3-libc@1.0.0", "file": "index.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```