The application reaches two cryptographic uses in its dependencies. A third exists but is never called.

The entry point is `app/index.js`. It calls `liba.fingerprint`, which calls `libb.digest`. Separately, Express's `res.send` generates ETags.

- **Reachable: SHA-256 in `cbench-handler-express-libb`.** `index.js` line 4 calls `crypto.createHash('sha256')`. The path is `/fingerprint` → `liba.fingerprint` → `libb.digest`. `run.txt` shows the matching SHA-256 digest of "hello".
- **Reachable: SHA-1 in `etag`.** `index.js` lines 46–49 call `createHash('sha1')`. Express enables weak ETags by default (`application.js` line 95), and `res.send` calls `etagFn` (`response.js` lines 162 and 190). Both handlers call `res.send`, so this runs.
- **Unreachable: HMAC-SHA-256 in `cookie-signature`.** `index.js` lines 19–23 call `createHmac('sha256')` inside `sign`. Only `res.cookie` with `signed: true` calls it, and the app never sets a cookie.

I left out `crypto.timingSafeEqual` in `cookie-signature`. It compares values and isn't one of the cryptographic operations you listed. I also found no other `crypto` use in the installed packages.

```json
{"claims": [
{"component": "cbench-handler-express-libb", "file": "index.js", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"},
{"component": "etag", "file": "index.js", "lines": [46, 49], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "cookie-signature", "file": "index.js", "lines": [19, 23], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}
]}
```