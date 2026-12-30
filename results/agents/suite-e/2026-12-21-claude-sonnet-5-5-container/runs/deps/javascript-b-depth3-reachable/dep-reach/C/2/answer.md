The application reaches one cryptographic use in its dependencies, and it never calls any other. It is an HMAC-SHA-256 call in `cbench-depth3-libc` at `index.js` line 6: `crypto.createHmac('sha256', KEY).update(data).digest()`.

The scanner's call chain shows how the entry point gets there:
- `app/index.main` calls `app/index.run`.
- `run` calls `liba.seal`, which calls `libb.seal`.
- `libb.seal` calls `libc.mac`, which calls `libc.digest`, and `digest` makes the HMAC call.

I took the call chain from the scanner and didn't read the application's own code to confirm it. A text search of the project's JavaScript and TypeScript files found no other crypto calls. The only match outside that file is `libc/index.js`, a second copy of the same code that sits outside `node_modules`. It isn't an installed dependency of the application, so I haven't listed it as a use.

```json
{"claims": [{"component": "pkg:npm/cbench-depth3-libc@1.0.0", "file": "index.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```