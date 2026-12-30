The application's dependencies contain one cryptographic use, and the application never reaches it.

- **The use:** `cbench-depth3-libc` computes an HMAC-SHA-256 in `index.js` at line 6, with `crypto.createHmac('sha256', KEY)`.
- **The dependency chain:** `app` depends on `cbench-depth3-liba`, which depends on `cbench-depth3-libb`, which depends on `cbench-depth3-libc`.
- **Why it's unreachable:** the entry point, `app/index.js`, only calls `main()`, and `main()` only logs "hello". The function `run()` would call `liba.seal`, then `libb.seal`, then `libc.mac`, and so reach the HMAC. Nothing calls `run()`, so no call path from the entry point gets there.

I read the four source files directly, and the scanner's inventory agrees. It lists no other cryptographic use in the dependencies.

```json
{"claims": [{"component": "pkg:npm/cbench-depth3-libc@1.0.0", "file": "index.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```