The application's entry point (`app/index.js`) reaches one cryptographic use in its dependencies, and no dependency crypto goes unreached.

The call chain is `app/index.js` → `liba.seal` → `libb.seal` → `libc.mac`. In `libc`, `mac` calls `crypto.createHmac('sha256', KEY)`. That is an HMAC-SHA-256 with a hard-coded key, at line 6 of `cbench-depth3-libc/index.js`. The installed copies in `app/node_modules` match the sources.

`liba` and `libb` make no cryptographic calls of their own. They only forward the call. I found no other crypto use in any dependency, so there are no unreachable claims.

```json
{"claims": [{"component": "cbench-depth3-libc", "file": "index.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```