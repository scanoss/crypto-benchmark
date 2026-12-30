Of the three cryptographic uses in dependencies, one is reachable from the entry point and two are not. My trace of the reachable one disagrees with the scanner, which marked all three unreachable.

- **`etag` 1.8.1, SHA-1 (`index.js` 46–47): reachable.** `app/index.js` registers `app.get('/health', health)`, and `health` calls `res.send('ok')`. In Express's `response.js`, `send` builds an ETag with the `etag fn` setting. `application.js` sets that to `weak` by default. The generator in `utils.js` calls `etag(buf)`, which hashes the body with SHA-1. A request to `/health` runs this. The scanner called it unreachable, but I read the call path in the source, so I'm overriding it.
- **`cookie-signature` 1.2.2, HMAC-SHA-256 (`index.js` 19–20): unreachable.** Express imports `sign` in `response.js`, but only `res.cookie` with a secret would call it. The app never calls `res.cookie`.
- **`cbench-handler-express-libb` 1.0.0, SHA-256 (`index.js` 4): unreachable.** The only path to it is `fingerprint()` in the app, which calls `liba.fingerprint`, which calls `libb.digest`. The app never registers `fingerprint` as a route, so nothing calls it. The self-test request to `/fingerprint` only gets Express's default 404 response.

I didn't run the app, so this rests on reading the source.

```json
{"claims": [
{"component": "pkg:npm/etag@1.8.1", "file": "index.js", "lines": [46, 47], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "pkg:npm/cookie-signature@1.2.2", "file": "index.js", "lines": [19, 20], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:npm/cbench-handler-express-libb@1.0.0", "file": "index.js", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"}
]}
```