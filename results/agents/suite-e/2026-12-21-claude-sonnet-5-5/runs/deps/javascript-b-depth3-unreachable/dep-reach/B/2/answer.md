The inventory lists one cryptographic use in the dependencies, and the scanner marks it unreachable from the application's entry point.

- **Where:** `index.js`, line 6, in `cbench-depth3-libc@1.0.0`. It computes an HMAC-SHA-256 with `crypto.createHmac`.
- **How it is pulled in:** The dependency path is `cbench-depth3-liba`, then `cbench-depth3-libb`, then `cbench-depth3-libc`.
- **Why unreachable:** The scanner found no call path from the application's entry point to `cbench-depth3-libc/index.digest`. I took that verdict from the inventory and did not trace the call graph myself.

No dependency cryptography is reachable. HMAC-SHA-256 is a symmetric MAC, and the scanner marks its post-quantum status as not applicable.

```json
{"claims": [{"component": "pkg:npm/cbench-depth3-libc@1.0.0", "file": "index.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```