The application's entry point is `app/index.js`. It calls `liba.seal`, which calls `libb.seal`, which calls `libc.mac`. `libc.mac` runs `crypto.createHmac('sha256', ...)`.

That is the only cryptographic use in the three dependencies, and it is reachable. `liba` and `libb` contain no cryptography of their own, and no dependency has an unreachable use. I read the installed copies under `app/node_modules` and did not run anything.

```json
{"claims": [{"component": "cbench-depth3-libc", "file": "index.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```