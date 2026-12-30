Three cryptographic uses sit inside the application's dependencies. Two are reachable from the entry point and one is not. I read the code but did not run the application.

- **`cbench-handler-express-libb/index.js`, line 4 (SHA-256): reachable.** The `/fingerprint` handler in `app/index.js` calls `liba.fingerprint`. That calls `libb.digest`, which runs `crypto.createHash('sha256')`.
- **`etag/index.js`, lines 46–50 (SHA-1): reachable.** Express's `res.send`, which both handlers call, builds a weak ETag by default. That passes the response body to the `etag` module, which hashes it with SHA-1.
- **`cookie-signature/index.js`, lines 19–23 (HMAC-SHA-256): unreachable.** Only `res.cookie` in Express calls `sign`, and only for signed cookies. The application never calls it. The `unsign` function in the same file only re-calls `sign`, so it is also unreachable.

I left out `crypto.timingSafeEqual` in `cookie-signature`. It only compares two values and doesn't hash, sign or encrypt anything.

The application's own code does no cryptography. A search of the other installed packages found no other `crypto`, `tls` or `https` calls. The `https` match in `express/lib/application.js` is only a comment.

```json
{"claims": [
{"component": "cbench-handler-express-libb", "file": "index.js", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"},
{"component": "etag", "file": "index.js", "lines": [46, 50], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "cookie-signature", "file": "index.js", "lines": [19, 23], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}
]}
```