The application reaches one cryptographic use in its dependencies. It never calls any other, because there is no other.

The inventory lists a single finding, and my search of the installed files turned up no other crypto calls. It is an HMAC-SHA-256 call, `crypto.createHmac('sha256', KEY)`, at line 6 of `index.js` in `cbench-depth3-libc@1.0.0`. The scanner marks it reachable, with this call chain from the app's `main`:

1. `main` calls `run` in the app.
2. `run` calls `seal` in `cbench-depth3-liba`.
3. That calls `seal` in `cbench-depth3-libb`.
4. That calls `mac` in `cbench-depth3-libc`.
5. `mac` calls `digest`, which is the HMAC call.

I did not trace the call path myself. I only grepped for `crypto` and confirmed that the file and line match the finding.

The `liba`, `libb` and `libc` directories at the project root appear to be source copies of the packages. Their `libc/index.js` has the same line, but I counted only the installed copy under `app/node_modules`.

```json
{"claims": [{"component": "pkg:npm/cbench-depth3-libc@1.0.0", "file": "index.js", "lines": [6, 6], "algorithm": "HMAC-SHA-256", "what": "mac", "verdict": "reachable"}]}
```