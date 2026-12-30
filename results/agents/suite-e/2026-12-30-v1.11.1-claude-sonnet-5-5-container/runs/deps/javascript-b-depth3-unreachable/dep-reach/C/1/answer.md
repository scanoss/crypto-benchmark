The dependencies contain one cryptographic use, and the application never reaches it.

The application's entry point is `app/index.js`. It imports `cbench-depth3-liba` and defines `run()`, which calls `liba.seal`. Nothing calls `run()`, and `main()` only prints "hello".

The chain below that is `liba.seal`, then `libb.seal`, then `libc.mac`. `libc.mac` calls `crypto.createHmac('sha256', KEY)` at `index.js` line 6 of `cbench-depth3-libc`. That chain only runs if `run()` is called, so no call path from the entry point reaches the HMAC-SHA-256 use.

```json
{"claims": [{"component": "pkg:npm/cbench-depth3-libc@1.0.0", "file": "index.js", "lines": [6, 6], "algorithm": "HMAC-SHA-256", "what": "mac", "verdict": "unreachable"}]}
```