The dependencies contain one cryptographic use, and the application never reaches it.

- **The use:** `cbench-depth3-libc` calls `crypto.createHmac('sha256', KEY)` at line 6 of `index.js`. That is an HMAC-SHA-256 MAC.
- **The dependency chain:** `app` depends on `liba`, which depends on `libb`, which depends on `libc`. The calls run `liba.seal`, then `libb.seal`, then `libc.mac`, which makes the HMAC call.
- **Why it's unreachable:** `app/index.js` is the entry point. It defines `run()`, which calls `liba.seal`. Nothing calls `run()`. The only thing the entry point executes is `main()`, which just logs "hello". So no call path from the entry point gets to the HMAC call.

```json
{"claims": [{"component": "pkg:npm/cbench-depth3-libc@1.0.0", "file": "index.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```