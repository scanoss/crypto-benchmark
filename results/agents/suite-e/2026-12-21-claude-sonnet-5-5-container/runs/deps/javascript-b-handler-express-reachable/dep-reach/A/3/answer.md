Three uses turned up in the installed dependencies. Two are reachable from the entry point and one isn't.

- **`cbench-handler-express-libb`, `index.js:4`: SHA-256 hash, reachable.** The entry point's `/fingerprint` handler calls `liba.fingerprint`. That calls `libb.digest`, which calls `createHash('sha256')`. `run.txt` shows the SHA-256 of "hello", which fits.
- **`etag`, `index.js:46–48`: SHA-1 hash, reachable.** `res.send` in the app's handlers calls Express's ETag function, because the default `etag` setting is `weak`. That function calls `etag()`, which calls `createHash('sha1')`.
- **`cookie-signature`, `index.js:19–23`: HMAC-SHA-256, unreachable.** `res.cookie` reaches this code only for signed cookies, and the app never sets a cookie.

I left `timingSafeEqual` in `cookie-signature`'s `unsign` out because it is a comparison, not a hash, MAC or other listed operation. `unsign` is also never called.

I read these `node_modules` files and nothing else. I did not run the app, and I did not check `.package-lock.json` for packages that aren't installed.

```json
{"claims": [
{"component": "cbench-handler-express-libb", "file": "index.js", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"},
{"component": "etag", "file": "index.js", "lines": [46, 48], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "cookie-signature", "file": "index.js", "lines": [19, 23], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}
]}
```