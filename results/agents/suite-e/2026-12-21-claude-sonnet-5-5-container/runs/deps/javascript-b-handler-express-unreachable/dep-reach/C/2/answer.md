Three cryptographic uses sit inside dependencies. Only the SHA-1 in `etag` is reachable from the entry point.

- **`etag` 1.8.1, SHA-1 (`index.js` 46–47): reachable.**
  - The entry point `app/index.js` registers `/health`, and that handler calls `res.send('ok')`.
  - Express's `res.send` (`response.js` ~162–191) calls the ETag generator, and that generator calls `etag`'s `createHash('sha1')`.
  - The scanner marked this finding unreachable. I overrode it after reading the code.
  - The app's own run, `run.txt`, only requested `/fingerprint`. The `/health` route is registered, though, so a call path exists.
- **`cbench-handler-express-libb` 1.0.0, SHA-256 (`index.js` 4): unreachable.** `liba.fingerprint` calls it, but the only caller of `liba.fingerprint` is the `fingerprint` handler. That handler is never registered with `app.get`. This agrees with `run.txt`, where the request got "Cannot GET /fingerprint".
- **`cookie-signature` 1.2.2, HMAC-SHA-256 (`index.js` 19–20): unreachable.** Express imports `sign` for `res.cookie`, but the app never calls it. I did not trace the call sites in `express/lib/response.js` to confirm that. Treat this verdict as less certain than the other two.

```json
{"claims": [
{"component": "pkg:npm/etag@1.8.1", "file": "index.js", "lines": [46, 47], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "pkg:npm/cbench-handler-express-libb@1.0.0", "file": "index.js", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:npm/cookie-signature@1.2.2", "file": "index.js", "lines": [19, 20], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}
]}
```