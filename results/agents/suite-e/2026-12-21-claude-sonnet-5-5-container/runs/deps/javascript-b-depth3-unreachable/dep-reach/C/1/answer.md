The application's entry point never reaches any dependency cryptography. I found one cryptographic use in the dependencies, and it is unreachable.

- **Use found:** `cbench-depth3-libc@1.0.0`, `index.js` line 6, calls `crypto.createHmac('sha256', KEY)`. This is HMAC-SHA-256.
- **Dependency chain:** the app depends on `cbench-depth3-liba`, which depends on `cbench-depth3-libb`, which depends on `cbench-depth3-libc`.
- **Call chain in the dependencies:** `liba.seal` calls `libb.seal`, which calls `libc.mac`, which runs the HMAC.
- **Why it is unreachable:** `app/index.js` defines `run(data)`, and `run` is the only function that calls `liba.seal`. Nothing ever calls `run`. The entry point only runs `main()`, which logs "hello". So no call path runs the HMAC.

The scanner's inventory agrees: it lists this one finding and marks it unreachable. I read the source of the app and the three libraries to confirm this.

```json
{"claims": [{"component": "pkg:npm/cbench-depth3-libc@1.0.0", "file": "index.js", "lines": [6, 6], "algorithm": "HMAC-SHA-256", "what": "mac", "verdict": "unreachable"}]}
```