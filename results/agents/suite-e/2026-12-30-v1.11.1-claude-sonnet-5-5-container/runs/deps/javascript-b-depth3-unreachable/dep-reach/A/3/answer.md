The application's entry point is `app/index.js`. It calls `main()`, which only logs "hello". The `run()` function, which would call `liba.seal`, is never invoked. So the one cryptographic use in the dependencies is never reached.

The only use is in `cbench-depth3-libc`, in `index.js` at line 5 (the `mac` function). It computes an HMAC-SHA-256 with `crypto.createHmac('sha256', KEY)`. The call chain that would reach it is `run()` → `liba.seal` → `libb.seal` → `libc.mac`. Nothing calls `run()`, so the verdict is unreachable.

I read the installed copies under `app/node_modules`. The other directories (`liba`, `libb`, `libc`) hold the package sources and `dist` the tarballs. I did not read those.

```json
{"claims": [{"component": "cbench-depth3-libc", "file": "index.js", "lines": [5, 5], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```