The app's entry point is `app/index.js`. Its call chain is `main`, then `run`, `liba.seal`, `libb.seal`, `libc.mac`, and finally `crypto.createHmac`. The only cryptographic use inside any dependency is in `cbench-depth3-libc`. It is an HMAC-SHA256 call at line 6 of `index.js`, and it is reachable. `liba` and `libb` contain no crypto calls of their own, and the app never calls anything unreachable. I read the installed copies under `app/node_modules`. I did not run the app.

```json
{"claims": [{"component": "cbench-depth3-libc", "file": "index.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```