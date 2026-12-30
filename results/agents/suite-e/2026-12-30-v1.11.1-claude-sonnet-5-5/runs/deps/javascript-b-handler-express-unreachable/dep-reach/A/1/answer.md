I found three cryptographic uses in the dependencies. Two are reachable from the entry point, `app/index.js`, and one is not. I only had file-reading and search tools, so the reachability judgments come from reading the code rather than running the app.

**Reachable**
- `cbench-handler-express-libb`, `index.js` line 4, SHA-256 hash. The entry point calls `liba.fingerprint` in the `/fingerprint` handler. That calls `libb.digest`, which runs `crypto.createHash('sha256')`.
- `etag`, `index.js` lines 46–49, SHA-1 hash. Express uses the `etag` package, via `lib/utils.js`, to generate an ETag when `res.send` sends a string body. Both handlers call `res.send`, so this runs.

**Unreachable**
- `cookie-signature`, `index.js` lines 19–23, HMAC-SHA-256. Express only imports `sign`, in `lib/response.js`, for `res.cookie` with a signed cookie. The app never sets a cookie.
- I did not claim `unsign` at line 40. Its `exports.sign` call is not a separate crypto call. Its `crypto.timingSafeEqual` call at line 45 is a comparison, not one of the listed operations. Nothing in Express calls `unsign` anyway.

```json
{"claims": [
{"component": "cbench-handler-express-libb", "file": "index.js", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"},
{"component": "etag", "file": "index.js", "lines": [46, 49], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "cookie-signature", "file": "index.js", "lines": [19, 23], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}
]}
```