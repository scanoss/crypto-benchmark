The application's entry point is `app/index.js`. It reaches one cryptographic use in its dependencies, and I found no unreachable ones.

The call path is `main` → `run` → `liba.seal` → `libb.seal` → `libc.mac`. In `cbench-depth3-libc`, `mac` calls `crypto.createHmac('sha256', KEY)` on line 6 of `index.js`. That is an HMAC with SHA-256, and it is reachable.

`liba` and `libb` only pass the data along and do no cryptography themselves. `libc` exports only `mac`, so nothing else in it is left uncalled.

```json
{"claims": [{"component": "cbench-depth3-libc", "file": "index.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```