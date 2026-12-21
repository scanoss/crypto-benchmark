The entry point is `app/index.js`. It only calls `main()`, which logs "hello". `run()` is the only function that reaches `liba.seal`, and nothing calls `run()`. The call chain `liba.seal`, then `libb.seal`, then `libc.mac`, then `createHmac` is therefore never executed from the entry point.

I found one cryptographic use in the dependencies. It is the HMAC-SHA256 call in `cbench-depth3-libc`, at line 6 of `index.js`. It is unreachable.

```json
{"claims": [{"component": "cbench-depth3-libc", "file": "index.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```