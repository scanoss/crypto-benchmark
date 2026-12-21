The inventory lists one cryptographic use in the dependencies, and the application reaches it from its entry point. I relied on the scanner's call chain and did not open the source files myself.

- **What it is:** an HMAC-SHA-256 call, `crypto.createHmac('sha256', KEY)`, at line 6 of `index.js` in `cbench-depth3-libc@1.0.0`.
- **How it is reached:** `main` calls `run`, which calls `seal` in `liba`, then `seal` in `libb`, then `mac` in `libc`, then `digest` in `libc`. The dependency path is `liba`, then `libb`, then `libc`.
- **Unreachable:** the inventory has no other findings, so I found no cryptographic use in the dependencies that the application never calls.
- **Post-quantum:** the scanner marks HMAC-SHA-256 as not applicable for post-quantum status.

```json
{"claims": [{"component": "pkg:npm/cbench-depth3-libc@1.0.0", "file": "index.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```