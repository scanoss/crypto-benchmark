The inventory lists one cryptographic use in the dependencies, and the application never reaches it.

- **Unreachable:** `index.js`, line 6, in `cbench-depth3-libc@1.0.0`, calls `crypto.createHmac('sha256', KEY)`. That is HMAC-SHA-256. The scanner marks it unreachable. Its dependency path is `liba`, then `libb`, then `libc`. The only call chain it shows is the function `digest` inside `libc` itself, so no path from the application's entry point leads to it.
- **Reachable:** none.

I took the reachability verdict from the scanner's inventory. I didn't trace the call graph myself.

```json
{"claims": [{"component": "pkg:npm/cbench-depth3-libc@1.0.0", "file": "index.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```