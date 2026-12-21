The application's entry point, `app/index.js`, reaches one cryptographic use in its dependencies, and I found no unreachable ones.

The call path is `app/index.js` → `liba.seal` → `libb.seal` → `libc.mac`. `libc.mac` is in `cbench-depth3-libc/index.js` at line 6, where `crypto.createHmac('sha256', KEY)` computes an HMAC-SHA-256. `liba` and `libb` only pass the data along and do no cryptography of their own.

I read only the four `index.js` files, not the `package.json` files or the lock file. I used the installed copies under `app/node_modules`.

```json
{"claims": [{"component": "cbench-depth3-libc", "file": "index.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```