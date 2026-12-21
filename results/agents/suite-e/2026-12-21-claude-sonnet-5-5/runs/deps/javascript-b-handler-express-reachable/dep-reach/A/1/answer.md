Three cryptographic uses sit inside dependencies. Two are reachable from the entry point `app/index.js` and one is not. I read the source with search and file reads only, and I did not run the app.

**Reachable**
- `cbench-handler-express-libb/index.js` line 4 computes SHA-256 with `createHash('sha256')`. The path is `main()`, then the `/fingerprint` route, then `liba.fingerprint`, then `libb.digest`.
- `etag/index.js` lines 46–50 compute SHA-1 with `createHash('sha1')`. Express's default `etag` setting is `weak`, so `res.send` in the `/health` and `/fingerprint` handlers calls the ETag generator, which calls `etag`.

**Unreachable**
- `cookie-signature/index.js` lines 19–23 compute HMAC-SHA-256 in `sign`. Express only calls `sign` from `res.cookie` when a secret is set, and the application never calls `res.cookie`. `unsign` (lines 36–47) is also never called. It calls `sign` and then `crypto.timingSafeEqual`. I did not list `unsign` as a separate claim.

The top-level `libb/index.js` has the same SHA-256 code as the `libb` package. It is not under `node_modules` and the application does not load it, so I left it out as a duplicate rather than a dependency.

```json
{"claims": [
{"component": "cbench-handler-express-libb", "file": "index.js", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"},
{"component": "etag", "file": "index.js", "lines": [46, 50], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "cookie-signature", "file": "index.js", "lines": [19, 23], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}
]}
```