Three cryptographic uses sit in the app's dependencies. Two are reachable from the entry point and one is not. I found them by reading `app/index.js` and searching `app/node_modules` for crypto calls. I traced the call paths by reading the code and did not run the app.

**Reachable**
- **`cbench-handler-express-libb`, `index.js` line 4:** `crypto.createHash('sha256')`. The `/fingerprint` route in `app/index.js` calls `liba.fingerprint`. That calls `libb.digest`, which makes the SHA-256 hash.
- **`etag`, `index.js` lines 46–49:** `createHash('sha1')`. Express enables weak ETags by default (`application.js` line 95). `res.send` in `response.js` (lines 162–191) therefore calls the ETag function on any non-empty body. Both routes call `res.send` with a non-empty body: `'ok'` for `/health` and the hex digest for `/fingerprint`.

**Unreachable**
- **`cookie-signature`, `index.js` lines 19–23:** `createHmac('sha256', secret)` inside `sign`. `unsign` also reaches it, through `sign`. The app never sets or reads signed cookies and never sets a cookie secret, so nothing calls either function.

I left out `crypto.timingSafeEqual` at line 45 of the same file. It compares two buffers and doesn't fit any of the listed use types.

```json
{"claims": [
{"component": "cbench-handler-express-libb", "file": "index.js", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"},
{"component": "etag", "file": "index.js", "lines": [46, 49], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "cookie-signature", "file": "index.js", "lines": [19, 23], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}
]}
```