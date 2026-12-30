The application has one cryptographic use in its installed dependencies, and the entry point reaches it. It is an HMAC-SHA-256 call in `cbench-depth3-libc`, at line 6 of `index.js`.

The call path is:
- `app/index.js` calls `main()`, which calls `run()`.
- `run()` calls `liba.seal()`, which calls `libb.seal()`.
- `libb.seal()` calls `libc.mac()`, which calls `crypto.createHmac('sha256', KEY)`.

I read all four JavaScript files in `app/node_modules` and found no other cryptographic calls, so nothing is unreachable. The `liba` and `libb` packages contain no cryptography of their own. I also did not use the copies of the libraries in `<workdir>/liba`, `libb` and `libc`, because the app installs its own copies under `node_modules`.

```json
{"claims": [{"component": "cbench-depth3-libc", "file": "index.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```