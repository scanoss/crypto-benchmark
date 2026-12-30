The scan found one cryptographic use in the dependencies, and the application reaches it from its entry point.

- **Reachable:** `cbench-depth3-libc@1.0.0`, in `index.js` at line 6, calls `crypto.createHmac('sha256', KEY).update(data).digest()`. This computes an HMAC-SHA-256 tag. The call path is `cbench-depth3-liba` `seal`, then `cbench-depth3-libb` `seal`, then `cbench-depth3-libc` `mac` and `digest`.
- **Unreachable:** none. The inventory has no other findings.

I also searched the JavaScript and TypeScript files for other crypto calls. The only matches were that same call in `app/node_modules/cbench-depth3-libc/index.js` and in a copy at `libc/index.js`. I counted the copy once, because it is the same code. I couldn't run a wider shell search because Bash was denied.

```json
{"claims": [{"component": "pkg:npm/cbench-depth3-libc@1.0.0", "file": "index.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```