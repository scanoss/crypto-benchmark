Of the cryptography in the dependencies, one use is reachable from the entry point and two are not. The route that would call the other two is never registered.

The entry point is `app/index.js`. It registers only `GET /health`. Its `fingerprint` handler, which calls `liba.fingerprint`, is never attached to a route. This matches `run.txt`, where the request to `/fingerprint` returned `Cannot GET /fingerprint`.

- **`etag` (SHA-1), reachable.** `etag/index.js` lines 47–49 hash the response body with `createHash('sha1')`. `res.send('ok')` in the `/health` handler reaches it, because Express turns on weak ETags by default (`application.js` line 95). The path is `res.send`, then `etagFn`, then `etag()`.
- **`cbench-handler-express-libb` (SHA-256), unreachable.** `index.js` line 4 calls `createHash('sha256')`. Only `liba.fingerprint` calls it, and nothing registered ever runs that function.
- **`cookie-signature` (HMAC-SHA-256), unreachable.** `index.js` lines 19–22 sign a cookie with `createHmac('sha256', …)`. Express calls it only from `res.cookie` when a cookie is signed (`response.js` line 762), and the app never sets a cookie. The `timingSafeEqual` call in `unsign` is a comparison rather than one of the listed operations, so I left it out.

I read the installed copies under `app/node_modules`. The `liba` and `libb` copies match the source directories. My grep covered the common crypto calls across `node_modules` and found only the uses above. I did not search for every possible crypto API.

```json
{"claims": [
{"component": "etag", "file": "index.js", "lines": [47, 49], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "cbench-handler-express-libb", "file": "index.js", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"},
{"component": "cookie-signature", "file": "index.js", "lines": [19, 22], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}
]}
```