The dependencies contain one cryptographic use, and the application never reaches it.

The use is an HMAC-SHA-256 call, `crypto.createHmac('sha256', KEY)`, at line 6 of `index.js` in `cbench-depth3-libc`. The chain of dependencies is app → `cbench-depth3-liba` → `cbench-depth3-libb` → `cbench-depth3-libc`.

I read the source to check the scanner's "unreachable" result. The entry point, `app/index.js`, defines `run()`, which calls `liba.seal` → `libb.seal` → `libc.mac`, the function that makes the HMAC. But nothing calls `run()`. The entry point only runs `main()`, which logs "hello". So no call path from the entry point gets to the HMAC.

```json
{"claims": [{"component": "pkg:npm/cbench-depth3-libc@1.0.0", "file": "index.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```