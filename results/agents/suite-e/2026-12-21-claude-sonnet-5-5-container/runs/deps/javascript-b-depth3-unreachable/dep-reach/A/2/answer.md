The application has one cryptographic use in its dependencies, and its entry point never reaches it.

The entry point is `app/index.js`. It requires `cbench-depth3-liba`, but `main()` only logs "hello". The function `run()` is the only caller of `liba.seal`, and nothing calls `run()`.

The dependency chain is `liba.seal` → `libb.seal` → `libc.mac`. In `cbench-depth3-libc/index.js`, line 6, `mac()` calls `crypto.createHmac('sha256', KEY)`. This is an HMAC-SHA-256 with a hardcoded key. No call path from the entry point runs it, so it is unreachable.

`liba` and `libb` contain no cryptographic calls of their own.

```json
{"claims": [{"component": "cbench-depth3-libc", "file": "index.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```