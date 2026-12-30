The application's entry point is `app/index.js`. Its call chain is `main`, then `run`, then `liba.seal`, then `libb.seal`, then `libc.mac`, which calls `crypto.createHmac('sha256', …)`. That HMAC-SHA-256 call is the only cryptographic use in any dependency, and it is reachable. I read all four source files; the three dependencies are `cbench-depth3-liba`, `-libb` and `-libc`. I found no unreachable cryptography in them.

```json
{"claims": [{"component": "cbench-depth3-libc", "file": "index.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```