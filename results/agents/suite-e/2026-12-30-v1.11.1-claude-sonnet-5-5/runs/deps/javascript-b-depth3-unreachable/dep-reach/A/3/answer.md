The application's entry point is `app/index.js`. It only calls `main()`, which logs "hello". `run()` is the only function that calls `liba.seal`, and nothing calls `run()`. So the chain `liba.seal`, then `libb.seal`, then `libc.mac`, then `createHmac` is never executed from the entry point.

The only cryptographic use in the dependencies is one HMAC-SHA256 call in `cbench-depth3-libc`, at line 6 of `index.js`. I read the sources of all three dependencies (`liba`, `libb`, `libc`). I did not run anything.

```json
{"claims": [{"component": "cbench-depth3-libc", "file": "index.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```