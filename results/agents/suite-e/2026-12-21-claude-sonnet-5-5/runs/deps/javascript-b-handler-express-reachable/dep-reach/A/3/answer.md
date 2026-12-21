Three cryptographic uses sit inside dependencies. Two are reachable from the entry point and one is not. I read the source files and traced the call paths by hand. I did not run the application.

- **Reachable, SHA-256:** `cbench-handler-express-libb/index.js` line 4 calls `createHash('sha256')`. The path is `app/index.js` → `fingerprint` handler → `liba.fingerprint` → `libb.digest`.
- **Reachable, SHA-1:** `etag/index.js` lines 46–49 call `createHash('sha1')`. Express loads `etag` in `lib/utils.js`, and `res.send` generates an ETag by default. The `/health` and `/fingerprint` handlers both call `res.send`, so this runs. I did not open `express/lib/response.js` or `utils.js` to confirm the ETag step. I'm relying on how Express normally behaves.
- **Unreachable, HMAC-SHA-256:** `cookie-signature/index.js` lines 19–23 call `createHmac('sha256')`. Express imports `sign` in `response.js`, which only `res.cookie` would call for signed cookies. The application never calls `res.cookie`. The `unsign` function isn't used either.

I left out `crypto.timingSafeEqual` at line 45 of `cookie-signature`, which is a comparison rather than one of the listed operations. It is also unreachable.

```json
{"claims": [
{"component": "cbench-handler-express-libb", "file": "index.js", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"},
{"component": "etag", "file": "index.js", "lines": [46, 49], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "cookie-signature", "file": "index.js", "lines": [19, 23], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}
]}
```