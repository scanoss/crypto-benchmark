I found three cryptographic uses in the dependencies. One is reachable from the entry point, `app/index.js`, and two are not. I read the code but did not run it, apart from the captured `run.txt`.

- **Reachable:** `etag/index.js`, line 46–49, SHA-1 (`createHash('sha1')`). The app registers only `/health`, and `res.send('ok')` there makes Express compute a weak ETag through `etag`. This is also the path that runs when the app is started with `serve`.
- **Unreachable:** `cbench-handler-express-libb/index.js`, line 4, SHA-256 (`createHash('sha256')`). Only `liba.fingerprint` calls `libb.digest`, and the app never registers a `/fingerprint` route, so nothing calls it. `run.txt` shows the request to `/fingerprint` returning 404 (`Cannot GET /fingerprint`).
- **Unreachable:** `cookie-signature/index.js`, line 19–23, HMAC-SHA-256 (`createHmac('sha256', ...)` inside `sign`). Express calls `sign` only when `res.cookie` is used with a secret, and the app never does that.

`cookie-signature` also calls `timingSafeEqual` at line 45. I didn't list it as a use because it compares two buffers and doesn't perform a cryptographic operation itself.

```json
{"claims": [
{"component": "etag", "file": "index.js", "lines": [46, 49], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "cbench-handler-express-libb", "file": "index.js", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"},
{"component": "cookie-signature", "file": "index.js", "lines": [19, 23], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}
]}
```