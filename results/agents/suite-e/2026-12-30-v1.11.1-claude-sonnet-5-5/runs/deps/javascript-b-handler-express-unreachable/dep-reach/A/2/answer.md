I found four cryptographic uses in the dependencies. One is reachable from the entry point, `app/index.js`, and three are not.

- **`etag` (SHA-1): reachable.** `app/node_modules/etag/index.js` line 46 hashes the response body with SHA-1. The app registers `/health`, and its handler calls `res.send('ok')`. Express's `res.send` calls the ETag function, which is enabled by default and set to `weak` in `application.js`, and that function calls `etag`. A caller who knows the hash is only an entity tag will see it as low-risk, but it is still SHA-1.
- **`cbench-handler-express-libb` (SHA-256): unreachable.** `index.js` line 4 calls `crypto.createHash('sha256')`. The app's `fingerprint` handler is the only thing that reaches it, through `liba.fingerprint` and then `libb.digest`. That handler is never registered with `app.get`. Only `/health` is registered. The internal `fetch` to `/fingerprint` therefore gets a 404.
- **`cookie-signature`, `sign` (HMAC-SHA-256): unreachable.** `index.js` lines 19–23 call `createHmac`. Express calls `sign` only from `res.cookie` with a signed cookie, at `response.js` line 762, and the app never calls that.
- **`cookie-signature`, `unsign` (HMAC-SHA-256): unreachable.** Lines 36–47 recompute the HMAC through `sign` and compare it with `crypto.timingSafeEqual`. The app doesn't use `unsign` or any cookie parser. I report it as one HMAC use at lines 40–46 (the `sign` call at line 40 and the compare at line 45), separate from the `sign` function itself. `timingSafeEqual` is a comparison, not a separate cryptographic operation.

I only read the files. I did not run the app.

```json
{"claims": [
{"component": "etag", "file": "index.js", "lines": [46, 49], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "cbench-handler-express-libb", "file": "index.js", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"},
{"component": "cookie-signature", "file": "index.js", "lines": [19, 23], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "cookie-signature", "file": "index.js", "lines": [40, 46], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}
]}
```