I found three cryptographic uses in the dependencies. Only the ETag SHA-1 hash in `etag` is reachable from the entry point.

The entry point is `app/index.js`. It registers only `GET /health`, and that handler calls `res.send('ok')`. The `fingerprint` handler is defined but never registered with `app.get`. This matches `run.txt`, where the request to `/fingerprint` returned 404.

- **`etag` (SHA-1): reachable.** `res.send` makes Express generate an ETag. That goes through `express/lib/utils.js` into `etag/index.js`, which calls `createHash('sha1')` at lines 46–50.
- **`cbench-handler-express-libb` (SHA-256): unreachable.** `digest` calls `createHash('sha256')` at line 4. It is only called through `liba.fingerprint`, and no route calls `fingerprint`.
- **`cookie-signature` (HMAC-SHA-256): unreachable.** `sign` is only called when `res.cookie` is used with `signed: true`, and the app never sets a cookie.

The first Bash output ran `cat -n` across two files, so the `libb` lines were numbered 8–12. Its real lines are 1–5, which puts the hash call at line 4.

```json
{"claims": [
{"component": "etag", "file": "index.js", "lines": [46, 50], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "cbench-handler-express-libb", "file": "index.js", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"},
{"component": "cookie-signature", "file": "index.js", "lines": [19, 23], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}
]}
```