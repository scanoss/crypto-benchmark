I found three cryptographic uses in the dependencies. Only one is reachable from the entry point, `app/index.js`. I traced this by reading the source. I did not run the app.

- **Reachable:** `etag/index.js` lines 46–50 compute a SHA-1 hash. The app's `/health` handler calls `res.send('ok')`, and Express builds the ETag for that response with this code.
- **Unreachable:** `cbench-handler-express-libb/index.js` line 4 computes a SHA-256 hash. The only caller is `liba.fingerprint`, and the app registers only `/health`, so `fingerprint` is never called. `run.txt` agrees: the `/fingerprint` request returned "Cannot GET /fingerprint".
- **Unreachable:** `cookie-signature/index.js` lines 19–23 compute an HMAC-SHA-256. They run only through `res.cookie` with signing, and the app never calls it.

The only Express files that load `etag` and `cookie-signature` are `lib/utils.js` and `lib/response.js`. My search for `createHash`, `createHmac`, `createSign` and similar calls found no other uses in `node_modules`.

```json
{"claims": [
{"component": "etag", "file": "index.js", "lines": [46, 50], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "cbench-handler-express-libb", "file": "index.js", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"},
{"component": "cookie-signature", "file": "index.js", "lines": [19, 23], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}
]}
```