The application calls one cryptographic operation inside its dependencies, and it is reachable. I found no unreachable uses.

The call path is:
- `app/index.js` calls `main()`, which calls `run()`, which calls `liba.seal()`.
- `liba.seal()` in `cbench-depth3-liba/index.js` (line 4) calls `libb.seal()`.
- `libb.seal()` in `cbench-depth3-libb/index.js` (line 4) calls `libc.mac()`.
- `libc.mac()` in `cbench-depth3-libc/index.js` (line 6) calls `crypto.createHmac('sha256', KEY)`. That is an HMAC-SHA256 with a hardcoded key.

I read the installed copies under `app/node_modules`. The `liba`, `libb` and `libc` folders and the `dist` tarballs in the project root are not what the application loads, so I left them out.

```json
{"claims": [{"component": "cbench-depth3-libc", "file": "index.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```