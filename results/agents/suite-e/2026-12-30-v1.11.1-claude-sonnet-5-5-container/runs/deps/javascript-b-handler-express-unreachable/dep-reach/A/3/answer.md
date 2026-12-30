Of the three cryptographic uses in the dependencies, one is reachable from the entry point and two are not.

The entry point is `app/index.js`. It registers only `/health`, and that handler calls `res.send('ok')`. The `fingerprint` function is defined but never registered as a route, so nothing calls it. I read the code and traced the calls by hand and did not run the application.

- **`etag`, SHA-1: reachable.** `res.send` in express generates an ETag by default. That calls `etag()`, which hashes the body with SHA-1 (`etag/index.js`, lines 46–49).
- **`cbench-handler-express-libb`, SHA-256: unreachable.** `digest` hashes with SHA-256 (`index.js`, line 4). Its only caller is `liba.fingerprint`, which no route reaches. The `/fingerprint` request in `run.txt` returned 404, which matches this.
- **`cookie-signature`, HMAC-SHA-256: unreachable.** `sign` is called only from express's `res.cookie` (`response.js`, line 762), and the application never calls that. The `timingSafeEqual` call in `unsign` is a comparison, not a cryptographic operation, so I did not list it.

```json
{"claims": [
{"component": "etag", "file": "index.js", "lines": [46, 49], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "cbench-handler-express-libb", "file": "index.js", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"},
{"component": "cookie-signature", "file": "index.js", "lines": [19, 23], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}
]}
```