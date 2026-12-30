The dependencies contain one cryptographic use, and the application never reaches it.

- **Where it is:** `cbench-depth3-libc@1.0.0`, in `index.js` at line 6. It calls `crypto.createHmac('sha256', KEY)`, which computes an HMAC-SHA-256 tag.
- **Dependency chain:** the application depends on `liba`, which depends on `libb`, which depends on `libc`.
- **Why it is unreachable:** `app/index.js` is the entry point. It defines `run()`, which would call `liba.seal`, then `libb.seal`, then `libc.mac`, and so reach the HMAC. Nothing calls `run()`. The entry point only runs `main()`, which logs "hello". No call path from the entry point gets to the HMAC.

I read the source of the entry point and of all three libraries. That confirmed the scanner's "unreachable" result.

```json
{"claims": [{"component": "pkg:npm/cbench-depth3-libc@1.0.0", "file": "index.js", "lines": [6, 6], "algorithm": "HMAC-SHA-256", "what": "mac", "verdict": "unreachable"}]}
```