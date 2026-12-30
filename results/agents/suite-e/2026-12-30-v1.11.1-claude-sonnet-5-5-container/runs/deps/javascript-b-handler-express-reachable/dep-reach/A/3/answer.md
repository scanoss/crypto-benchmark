Three cryptographic uses sit inside the installed dependencies. Two are reachable from the entry point, and one is not.

The entry point is `app/index.js`. It starts Express and serves `/health` and `/fingerprint`. The `/fingerprint` handler calls `liba.fingerprint`, which calls `libb.digest`.

- **Reachable, `cbench-handler-express-libb/index.js` line 4:** `crypto.createHash('sha256')`. The call path is `/fingerprint` → `liba.fingerprint` → `libb.digest`. I read the `liba` and `libb` sources directly. The `run.txt` file records a 200 response with a SHA-256 value, which fits this path.
- **Reachable, `etag/index.js` lines 47–50:** SHA-1 over the response body. `res.send()` in Express 5 generates an ETag by default. `express/lib/response.js` at lines 162–190 calls `etagFn`, which `express/lib/utils.js` builds on the `etag` package. Both handlers call `res.send`, so this runs. I did not run the app. This reachability comes from reading the Express source.
- **Unreachable, `cookie-signature/index.js` lines 18–23:** HMAC-SHA256 in `sign`. `express/lib/response.js` line 26 imports `sign` for signed cookies. The app never calls `res.cookie` with a signed cookie, so this never runs.
- **Unreachable, `cookie-signature/index.js` lines 43–46:** `crypto.timingSafeEqual` in `unsign`. It is only used when verifying signed cookies. The app uses no cookie middleware, so this never runs. I recorded it as a MAC comparison.
- **Not a use, `express/lib/application.js` line 587:** this is a comment, not a call.

```json
{"claims": [
{"component": "cbench-handler-express-libb", "file": "index.js", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"},
{"component": "etag", "file": "index.js", "lines": [47, 50], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "cookie-signature", "file": "index.js", "lines": [18, 23], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "cookie-signature", "file": "index.js", "lines": [43, 46], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}
]}
```