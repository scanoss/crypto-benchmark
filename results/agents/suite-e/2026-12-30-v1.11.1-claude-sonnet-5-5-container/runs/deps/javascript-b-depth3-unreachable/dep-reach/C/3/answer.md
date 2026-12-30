The dependencies contain one cryptographic use, and the application never reaches it.

It is an HMAC-SHA-256 call, `crypto.createHmac('sha256', KEY)`, at line 6 of `index.js` in `cbench-depth3-libc`. The scanner marks it unreachable, and I confirmed that by reading the source.

The entry point is `app/index.js`. Its `main()` only logs "hello". The function `run()` would call `liba.seal`, which calls `libb.seal`, then `libc.mac`, and so reach the HMAC. But nothing calls `run()`, so no call path from the entry point gets to it.

```json
{"claims": [{"component": "pkg:npm/cbench-depth3-libc@1.0.0", "file": "index.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```