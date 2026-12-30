The application's entry point is `app/index.js`. It calls only `main()`, which logs "hello". `run()` is never called. That means `liba.seal`, `libb.seal` and `libc.mac` are never run, so the one cryptographic use in the dependencies is unreachable.

That use is `crypto.createHmac('sha256', KEY)` in `cbench-depth3-libc/index.js`, line 6. It is an HMAC-SHA-256. The call chain that would reach it is `run` → `liba.seal` → `libb.seal` → `libc.mac`. Nothing calls `run`, so no path from the entry point gets there.

The installed copies of `liba`, `libb` and `libc` under `app/node_modules` are the only ones I read in full. I did not diff the `libb` and `libc` copies against the source folders. The `diff` I ran covered only `liba`, and it printed no differences.

```json
{"claims": [{"component": "cbench-depth3-libc", "file": "index.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```