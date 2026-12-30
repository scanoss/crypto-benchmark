The application's entry point is `app/index.js`. It calls only `main()`, which logs "hello". `run()` is never called, so the call chain `run` → `liba.seal` → `libb.seal` → `libc.mac` never executes from the entry point.

The only cryptographic use in the dependencies is one HMAC-SHA256 call in `cbench-depth3-libc`. It is unreachable. `liba` and `libb` only pass the data along and do no cryptography of their own.

```json
{"claims": [{"component": "cbench-depth3-libc", "file": "index.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```