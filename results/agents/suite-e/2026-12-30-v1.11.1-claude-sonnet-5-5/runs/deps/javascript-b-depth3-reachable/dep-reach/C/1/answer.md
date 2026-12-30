I found one cryptographic use in the dependencies, and the application reaches it from its entry point.

- **What it is:** `crypto.createHmac('sha256', KEY).update(data).digest()` at line 6 of `index.js` in `cbench-depth3-libc@1.0.0`. It computes an HMAC-SHA-256 tag. HMAC-SHA-256 is not a post-quantum concern.
- **How it is reached:** the inventory gives the call chain `cbench-depth3-liba/index.seal` → `cbench-depth3-libb/index.seal` → `cbench-depth3-libc/index.mac` → `cbench-depth3-libc/index.digest`. I took this chain from the scanner's output. I did not trace it through the application's own code.
- **What is never called:** nothing. A text search of the project's JavaScript files for crypto calls found only this one. The same code also appears in a `libc/` copy, which I did not count as a separate use.

```json
{"claims": [{"component": "pkg:npm/cbench-depth3-libc@1.0.0", "file": "index.js", "lines": [6, 6], "algorithm": "HMAC-SHA-256", "what": "mac", "verdict": "reachable"}]}
```