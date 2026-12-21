Of the three cryptographic uses in dependencies, one is reachable from the entry point (`etag`) and two are not. The `etag` result differs from the scanner, which marked all three unreachable.

- **`etag@1.8.1`, SHA-1, `index.js` lines 46–47: reachable.** `app/index.js` registers `health` with `app.get('/health', health)`, and `health` calls `res.send('ok')`. In Express, `res.send` builds an ETag when the `etag` setting is on, which is the default (`weak`, set in `application.js:95`). It does so through `etagFn(chunk, encoding)` at `response.js:190`, which runs the `etag` package's SHA-1 hash. A request to `/health` therefore reaches it. The demo's own `fetch` goes to `/fingerprint` and doesn't exercise it, but the path exists in the registered route.
- **`cbench-handler-express-libb@1.0.0`, SHA-256, `index.js` line 4: unreachable.** `fingerprint()` in `app/index.js` calls `liba.fingerprint`, which calls `libb.digest`. But `fingerprint` is never registered as a route and is never called, because only `/health` is registered. The `fetch` to `/fingerprint` therefore gets a 404 from Express's default handler.
- **`cookie-signature@1.2.2`, HMAC-SHA-256, `index.js` lines 19–20: unreachable.** Express only calls `sign` inside `res.cookie` (`response.js:762`), and the application never calls `res.cookie`.

```json
{"claims": [
{"component": "pkg:npm/etag@1.8.1", "file": "index.js", "lines": [46, 47], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "pkg:npm/cbench-handler-express-libb@1.0.0", "file": "index.js", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:npm/cookie-signature@1.2.2", "file": "index.js", "lines": [19, 20], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}
]}
```