Three cryptographic uses sit inside dependencies. Two are reachable from the entry point and one is not.

- **Reachable, `cbench-handler-express-libb/index.js` line 4:** it computes a SHA-256 hash with `crypto.createHash('sha256')`. The path is `app/index.js` → `fingerprint` → `liba.fingerprint` → `libb.digest`.
- **Reachable, `etag/index.js` lines 46–49:** it computes a SHA-1 hash with `createHash('sha1')` to build the ETag. Express calls it from `res.send`, which the app's `/health` and `/fingerprint` handlers invoke. Express sets `etag` to `weak` by default (`application.js` line 95), so `res.send` generates ETags for those responses.
- **Unreachable, `cookie-signature/index.js` lines 19–23:** it computes an HMAC-SHA256 in `sign`. Express only calls `sign` from `res.cookie` with a signed cookie, and the app never sets a cookie.

Bash was denied, so I could not run the app. The reachability calls come from reading the source. I only searched dependency `.js` files for `crypto`, `createHash`, `createHmac`, `createSign` and `randomBytes`, so crypto written another way would not show up.

```json
{"claims": [
{"component": "cbench-handler-express-libb", "file": "index.js", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"},
{"component": "etag", "file": "index.js", "lines": [46, 49], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "cookie-signature", "file": "index.js", "lines": [19, 23], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}
]}
```