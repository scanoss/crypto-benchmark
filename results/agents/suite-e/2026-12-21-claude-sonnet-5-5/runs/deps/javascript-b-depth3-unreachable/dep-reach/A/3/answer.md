The application's entry point is `app/index.js`. It only calls `main()`, which logs "hello". `run()` is the function that would call `liba.seal`, and nothing calls `run()`. So the chain `liba.seal` → `libb.seal` → `libc.mac` → `createHmac` is never reached from the entry point.

The only cryptographic use in the dependencies is in `cbench-depth3-libc`. It is an HMAC-SHA256 call on line 6 of `index.js`, and it is unreachable. I read the three dependency files in `app/node_modules` and found no other cryptographic calls. I didn't search the rest of the project tree for other dependencies.

```json
{"claims": [{"component": "cbench-depth3-libc", "file": "index.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```