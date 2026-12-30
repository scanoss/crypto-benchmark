The dependencies contain one cryptographic use, and the application never reaches it.

- **The use:** `cbench-depth3-libc@1.0.0` computes an HMAC-SHA-256 at `index.js` line 6 (`crypto.createHmac('sha256', KEY)…digest()`).
- **The call chain:** `libc.mac` is called by `libb.seal`, which is called by `liba.seal`.
- **Why it is unreachable:** `app/index.js` only calls `main()`, which logs "hello". `run()` is the only function that calls `liba.seal`, and nothing calls `run()`. So no path from the entry point gets to the HMAC.

The inventory tool also reports this finding as unreachable. I confirmed that by reading the source of the app and the three dependencies.

```json
{"claims": [{"component": "pkg:npm/cbench-depth3-libc@1.0.0", "file": "index.js", "lines": [6, 6], "algorithm": "HMAC-SHA-256", "what": "mac", "verdict": "unreachable"}]}
```