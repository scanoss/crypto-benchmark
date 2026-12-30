The application never reaches the one cryptographic use in its dependencies. The entry point, `app/index.js`, only calls `main()`, which logs "hello". `run()` is defined but nothing calls it, so it never reaches `liba.seal`.

The chain below the application is `cbench-depth3-liba` → `cbench-depth3-libb` → `cbench-depth3-libc`. In `cbench-depth3-libc`, `index.js` line 6 computes an HMAC-SHA-256 with `crypto.createHmac('sha256', KEY)`. This is the only use the scanner found. I read the application and the three library sources to confirm the call path.

```json
{"claims": [{"component": "pkg:npm/cbench-depth3-libc@1.0.0", "file": "index.js", "lines": [6, 6], "algorithm": "HMAC-SHA-256", "what": "mac", "verdict": "unreachable"}]}
```