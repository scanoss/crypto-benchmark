I found three cryptographic uses in the dependencies. I read the source of the app and these packages, but I did not run the app. One use is reachable and two are not.

- **etag, reachable.** `etag/index.js` lines 46–49 compute a SHA-1 hash of the response body. Express calls this when `res.send` runs. The app's registered `/health` handler calls `res.send('ok')`, so a call path exists from the entry point.
- **cbench-handler-express-libb, unreachable.** `libb/index.js` line 4 computes a SHA-256 hash. It is only called through `liba.fingerprint`, which is called by the app's `fingerprint` handler. That handler is never registered with `app.get`. Only `/health` is registered, so the app's own `/fingerprint` request returns a 404.
- **cookie-signature, unreachable.** `cookie-signature/index.js` lines 19–23 compute an HMAC-SHA-256 inside `sign`. This runs only for signed cookies, and the app never sets a cookie or uses a cookie secret.

I found these by searching the installed packages for `crypto` imports, `createHash`, `createHmac` and `randomBytes`. Only these three files matched.

```json
{"claims": [
{"component": "etag", "file": "index.js", "lines": [46, 49], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "cbench-handler-express-libb", "file": "index.js", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"},
{"component": "cookie-signature", "file": "index.js", "lines": [19, 23], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}
]}
```