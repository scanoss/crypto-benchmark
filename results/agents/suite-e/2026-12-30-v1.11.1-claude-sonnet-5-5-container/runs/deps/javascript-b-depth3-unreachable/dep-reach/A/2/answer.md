The application's entry point is `app/index.js`. It calls only `main()`, which logs "hello". `run()` is never called, so `liba.seal` is never reached from the entry point.

The call chain is `run` → `liba.seal` → `libb.seal` → `libc.mac` → `createHmac`. The entry point never starts it, so the one cryptographic use in the dependencies is unreachable.

That use is in `cbench-depth3-libc`, in `index.js` at line 6: `crypto.createHmac('sha256', KEY)`, which computes an HMAC-SHA-256.

The installed copies in `node_modules` match the sources in `liba`, `libb` and `libc`. I checked this with a diff for `liba` only, but I read the installed `libb` and `libc` files directly.

```json
{"claims": [{"component": "cbench-depth3-libc", "file": "index.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```