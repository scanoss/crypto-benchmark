The dependencies contain one cryptographic use, and the application never reaches it.

The use is an HMAC-SHA-256 call, `crypto.createHmac('sha256', KEY)`, at line 6 of `index.js` in `cbench-depth3-libc`. It sits at the end of the chain `cbench-depth3-liba`, then `cbench-depth3-libb`, then `cbench-depth3-libc`.

The entry point is `app/index.js`. It defines `run()`, which calls `liba.seal`, and `liba.seal` leads down to the HMAC call. But the file only ever executes `main()`, which logs "hello". Nothing calls `run()`, so no call path from the entry point runs the HMAC. That matches the scanner's own "unreachable" result.

```json
{"claims": [{"component": "pkg:npm/cbench-depth3-libc@1.0.0", "file": "index.js", "lines": [6, 6], "algorithm": "HMAC-SHA-256", "what": "mac", "verdict": "unreachable"}]}
```