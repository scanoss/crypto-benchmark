The application's entry point is `app/index.js`. It reaches one cryptographic use in a dependency, and that use is reachable. I found no unreachable uses.

The call path is `main()` → `run()` → `liba.seal()` → `libb.seal()` → `libc.mac()`. The last call does the cryptography: `crypto.createHmac('sha256', KEY)` in `cbench-depth3-libc/index.js`, line 6. This is HMAC-SHA-256 with a hardcoded key.

`cbench-depth3-liba` and `cbench-depth3-libb` only pass the data along and have no cryptographic calls of their own. I read the installed copy of `liba` and compared it with the source directory `../liba`. They match. I did not run the application. I did not compare `libb` or `libc` with their source directories either, so I read only their installed copies under `app/node_modules`.

```json
{"claims": [{"component": "cbench-depth3-libc", "file": "index.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```