The application has one cryptographic use in its dependencies, and its entry point reaches it. I read the sources in `liba`, `libb` and `libc` and the app's `index.js`. I did not run the app, and `node_modules` isn't installed, so I assumed the packed tarballs in `dist` match these directories.

The call path is:
- `app/index.js` calls `main()`, which calls `run()`, which calls `liba.seal()`.
- `liba` `seal()` calls `libb.seal()`.
- `libb` `seal()` calls `libc.mac()`.
- `libc` `mac()` calls `crypto.createHmac('sha256', KEY)` at line 6 of `index.js`. That is an HMAC-SHA-256 with a hardcoded key.

`liba` and `libb` make no cryptographic calls of their own. No dependency use is unreachable.

```json
{"claims": [{"component": "cbench-depth3-libc", "file": "index.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```