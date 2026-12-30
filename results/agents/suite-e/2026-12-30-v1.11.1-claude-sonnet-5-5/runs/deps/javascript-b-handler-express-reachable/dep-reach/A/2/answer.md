Three cryptographic uses exist in the dependencies. Two are reachable from the entry point and one is not. I read the source files and did not run anything, because Bash was denied.

- **`cbench-handler-express-libb`, `index.js` line 4: SHA-256 hash (reachable).** The call path is `app/index.js` `fingerprint()`, then `liba.fingerprint`, then `libb.digest`, which calls `createHash('sha256')`. The app's `/fingerprint` route runs this.
- **`etag`, `index.js` lines 46–50: SHA-1 hash (reachable).** I did not open Express's own source. This rests on Express's default behaviour of generating an ETag in `res.send()`. Both routes call `res.send()`, so `etag` runs for every response.
- **`cookie-signature`, `index.js` lines 19–23: HMAC-SHA-256 (unreachable).** `sign` is only used for signed cookies, and the app never calls `res.cookie` with signing or reads `req.signedCookies`.

`cookie-signature` line 45 also calls `crypto.timingSafeEqual`. That is a constant-time comparison, not a cryptographic operation under your definition, so I did not report it.

```json
{"claims": [
{"component": "cbench-handler-express-libb", "file": "index.js", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"},
{"component": "etag", "file": "index.js", "lines": [46, 50], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "cookie-signature", "file": "index.js", "lines": [19, 23], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}
]}
```