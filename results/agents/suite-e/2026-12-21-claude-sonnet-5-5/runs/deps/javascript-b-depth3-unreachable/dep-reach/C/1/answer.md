The dependencies contain one cryptographic use, and the application never reaches it.

- **Use:** `cbench-depth3-libc/index.js` line 6 computes an HMAC-SHA-256 with `crypto.createHmac('sha256', KEY)`.
- **Dependency chain:** the application depends on `cbench-depth3-liba`, which calls `cbench-depth3-libb`, which calls `cbench-depth3-libc`.
- **Why it is unreachable:** the entry point, `app/index.js`, defines `run()`, which would call `liba.seal` and so reach that HMAC. But nothing calls `run()`. The only thing executed is `main()`, which just logs "hello". No call path from the entry point reaches the HMAC.

I read the four source files directly to confirm this. The scanner's reachability result also reports the finding as unreachable.

```json
{"claims": [{"component": "pkg:npm/cbench-depth3-libc@1.0.0", "file": "index.js", "lines": [6, 6], "algorithm": "HMAC-SHA-256", "what": "mac", "verdict": "unreachable"}]}
```