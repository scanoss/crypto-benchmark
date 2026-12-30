Three cryptographic uses exist in the app's installed dependencies. Two are reachable from the entry point and one is not. I found them by searching the installed packages under `app/node_modules` for crypto calls. I traced reachability by reading the code. I did not run the app.

- **Reachable, SHA-256:** `app/index.js` serves `/fingerprint`. That handler calls `liba.fingerprint`, which calls `libb.digest`. `digest` runs `crypto.createHash('sha256')` at line 4 of `cbench-handler-express-libb/index.js`.
- **Reachable, SHA-1:** Express's `res.send` computes an ETag through the `etag` package, which runs `createHash('sha1')` at lines 46–49 of `etag/index.js`. I did not open Express's source. This rests on my knowledge that `res.send` generates ETags by default. Both `/health` and `/fingerprint` call `res.send`.
- **Unreachable, HMAC-SHA-256:** `cookie-signature`'s `sign` runs `createHmac('sha256')` at lines 19–23. Nothing in the app signs cookies, uses cookie middleware or sets a secret, so `sign` is never called. The call at line 40 sits inside `unsign`, which is also never called.
- **Unreachable, timing-safe compare:** `unsign` also calls `crypto.timingSafeEqual` at lines 43–46. It compares values and isn't a cryptographic operation in the scoring sense, so I left it out of the claims.

The top-level `liba/` and `libb/` folders are the source for the packages installed in `app/node_modules`. I reported only the installed copies.

```json
{"claims": [
{"component": "cbench-handler-express-libb", "file": "index.js", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"},
{"component": "etag", "file": "index.js", "lines": [46, 49], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "cookie-signature", "file": "index.js", "lines": [19, 23], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}
]}
```