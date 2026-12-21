The application's entry point is `app/index.js`. It only calls `main()`, which logs "hello". `run()` is the only function that calls `liba.seal`, and nothing calls `run()`. So the call chain `liba.seal` → `libb.seal` → `libc.mac` → `crypto.createHmac` never runs from the entry point.

The only cryptographic use in any dependency is one HMAC-SHA256 call in `cbench-depth3-libc` (`index.js`, line 6). It is unreachable.

```json
{"claims": [{"component": "cbench-depth3-libc", "file": "index.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```