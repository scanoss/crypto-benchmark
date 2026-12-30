Only one cryptographic use in the dependencies is reachable: SHA-1 in `etag`. The other two are not reachable.

I read the source and traced calls by hand, because Bash was denied and I could not run the app.

- **Entry point:** `app/index.js` registers one route, `/health`, whose handler calls `res.send('ok')`. The `fingerprint` function is defined but never registered as a route, and nothing else calls it. The `fetch` to `/fingerprint` therefore gets a 404.
- **`etag` (reachable):** Express's `res.send` generates a weak ETag by default (`express/lib/response.js` lines 162–191), and the `etag` package hashes the body with SHA-1 at lines 46–49. The `/health` response is non-empty, so this runs.
- **`cbench-handler-express-libb` (unreachable):** `liba.fingerprint` calls `libb.digest`, which computes SHA-256. The only caller of `liba.fingerprint` is the app's unrouted `fingerprint` function, so that hash never runs.
- **`cookie-signature` (unreachable):** its HMAC-SHA-256 `sign` is called only from Express's `res.cookie`, which the app never calls. I did not report `unsign`'s `crypto.timingSafeEqual` call at line 45, because it compares two values rather than performing a cryptographic operation.

```json
{"claims": [
{"component": "etag", "file": "index.js", "lines": [46, 49], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "cookie-signature", "file": "index.js", "lines": [19, 22], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "cbench-handler-express-libb", "file": "index.js", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"}
]}
```