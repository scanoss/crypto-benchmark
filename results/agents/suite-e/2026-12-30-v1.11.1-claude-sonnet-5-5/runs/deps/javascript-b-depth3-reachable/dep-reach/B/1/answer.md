The inventory has one cryptographic use in the dependencies, and the application reaches it from its entry point.

- **Reachable:** `cbench-depth3-libc@1.0.0`, file `index.js`, line 6. It calls `crypto.createHmac('sha256', KEY)`, which computes an HMAC-SHA-256 tag. The call path is `cbench-depth3-liba/index.seal`, then `cbench-depth3-libb/index.seal`, then `cbench-depth3-libc/index.mac`, then `cbench-depth3-libc/index.digest`. The dependency chain is liba → libb → libc.
- **Unreachable:** none. The inventory lists no other dependency findings.

HMAC-SHA-256 is a symmetric MAC. The scanner marks it as not affected by post-quantum migration.

```json
{"claims": [{"component": "pkg:npm/cbench-depth3-libc@1.0.0", "file": "index.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```