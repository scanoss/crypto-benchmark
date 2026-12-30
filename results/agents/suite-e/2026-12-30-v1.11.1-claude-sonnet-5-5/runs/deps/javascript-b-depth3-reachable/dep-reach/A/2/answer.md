The application reaches one cryptographic use in its dependencies, and it never calls any other.

The call path is `app/index.js` `main` → `run` → `liba.seal` → `libb.seal` → `libc.mac`. The last function calls `crypto.createHmac('sha256', KEY)` at line 6 of `cbench-depth3-libc/index.js`, which is HMAC-SHA-256. `liba` and `libb` only pass the call along and make no cryptographic calls of their own. I read the four source files directly and did not run the code.

```json
{"claims": [{"component": "cbench-depth3-libc", "file": "index.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```