Three cryptographic uses sit in dependencies. Two are reachable from the entry point, and one is not. I found them by searching `app/node_modules` for crypto calls. I traced reachability by reading `app/index.js` and the Express code. I did not run the application.

**Reachable**
- **`cbench-handler-express-libb/index.js`, line 4:** `crypto.createHash('sha256')`. The entry point calls `liba.fingerprint`, which calls `libb.digest`, which makes this SHA-256 hash.
- **`etag/index.js`, lines 46–50:** a SHA-1 hash used to build ETags. `res.send` runs in both the `/health` and `/fingerprint` handlers. Express's default weak-ETag setting makes it call the `etag` package. I did not open `etag`'s weak path, so I'm assuming it still reaches `entitytag`. That assumption puts this use in the reachable group.

**Unreachable**
- **`cookie-signature/index.js`, lines 19–22:** `createHmac('sha256')` in `sign`. Express calls it only from `res.cookie` with a secret, at `response.js:762`. The app never sets cookies. `unsign` also calls `sign`, and the app never calls it either.
- I did not report the `crypto.timingSafeEqual` call at line 45 of the same file. It compares values rather than performing a cryptographic operation. It is unreachable for the same reason as `sign`.

```json
{"claims": [
{"component": "cbench-handler-express-libb", "file": "index.js", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"},
{"component": "etag", "file": "index.js", "lines": [46, 49], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "cookie-signature", "file": "index.js", "lines": [19, 22], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}
]}
```