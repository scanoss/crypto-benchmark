The application's entry point is `app/index.js`. It calls only `main()`, which logs "hello". `run()` is never called, so `liba.seal` → `libb.seal` → `libc.mac` is never reached from the entry point.

The only cryptographic use in the dependencies is an HMAC-SHA256 in `cbench-depth3-libc`, at line 6 of `index.js`. It is unreachable.

```json
{"claims": [{"component": "cbench-depth3-libc", "file": "index.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```