The scanner marks all three uses unreachable. I disagree on one of them, the SHA-1 in `etag`.

The entry point is `app/index.js`. It routes only `/health`, and that handler calls `res.send('ok')`. The `fingerprint` handler is never registered with `app.get`, so `/fingerprint` returns 404. That is why `run.txt` shows "Cannot GET /fingerprint".

- **`etag@1.8.1`, `index.js` lines 46–47 (SHA-1): reachable.** `res.send('ok')` is on the `/health` path. In `express/lib/response.js` (lines 162–191), `send` calls `etagFn`. Express turns the `etag` setting on by default (`application.js` line 95), and it is compiled into `utils.wetag`, which uses the `etag` package. A non-empty body such as 'ok' skips the empty-body shortcut and reaches `createHash('sha1')`. I read the `etag` code at those lines. I did not run the app.
- **`cbench-handler-express-libb@1.0.0`, `index.js` line 4 (SHA-256): unreachable.** Only `liba.fingerprint` calls it, and `fingerprint` is never routed.
- **`cookie-signature@1.2.2`, `index.js` lines 19–20 (HMAC-SHA-256): unreachable.** Express imports `sign` in `response.js`, but it is only used by `res.cookie` with signed cookies. The app never calls that, and I did not trace the code beyond the import.

```json
{"claims": [
{"component": "pkg:npm/etag@1.8.1", "file": "index.js", "lines": [46, 47], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "pkg:npm/cbench-handler-express-libb@1.0.0", "file": "index.js", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:npm/cookie-signature@1.2.2", "file": "index.js", "lines": [19, 20], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}
]}
```