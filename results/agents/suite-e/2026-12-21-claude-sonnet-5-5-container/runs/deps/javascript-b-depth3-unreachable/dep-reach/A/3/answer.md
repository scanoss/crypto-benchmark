The application's entry point is `app/index.js`. The only cryptographic use in its dependencies is in `cbench-depth3-libc`, and it is unreachable.

- **What the entry point runs:** `main()` only logs "hello". `run()` is defined but never called, and nothing exports it.
- **Call chain, if `run` were called:** `run` calls `liba.seal`, which calls `libb.seal`, which calls `libc.mac`. That function calls `crypto.createHmac('sha256', KEY)` on line 6 of `index.js` in `cbench-depth3-libc`, which is an HMAC-SHA-256.
- **Why unreachable:** `main()` never calls `run`, so no path from the entry point reaches that HMAC.
- **Other dependencies:** `cbench-depth3-liba` and `cbench-depth3-libb` only forward calls. They make no cryptographic calls of their own.

```json
{"claims": [{"component": "cbench-depth3-libc", "file": "index.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```