The app's `main()` only logs "hello". It never calls `run()`, which is the only code that reaches `liba.seal`. So the one cryptographic use in the dependencies is never reached from the entry point.

The dependency chain is `app` → `cbench-depth3-liba` → `cbench-depth3-libb` → `cbench-depth3-libc`. I read the sources in the project's `liba`, `libb` and `libc` folders. I didn't check them against the copies under `app/node_modules`, which I only listed.

- **Use found:** `libc/index.js` line 6 calls `crypto.createHmac('sha256', KEY)`, an HMAC-SHA-256 with a hardcoded key.
- **Call path:** `run()` → `liba.seal` → `libb.seal` → `libc.mac` → `createHmac`. The path is complete, but nothing starts it. `run` is defined and never called, and the file's top level only calls `main()`.
- **Verdict:** unreachable.

`liba` and `libb` contain no cryptographic calls of their own. They only pass the data down.

```json
{"claims": [{"component": "cbench-depth3-libc", "file": "index.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```