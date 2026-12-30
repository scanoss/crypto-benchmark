Only three dependency files call cryptography, and the app's entry point reaches two of them. I read `app/index.js` and the matching dependency files. I did not run the app, so reachability comes from reading the code. My search covered `createHash`, `createHmac`, `createSign`, `createVerify`, `randomBytes`, `createCipher`, `pbkdf2`, `timingSafeEqual` and `crypto.`. A different crypto call that none of these patterns match could have been missed.

- **Reachable, SHA-256:** `app/index.js` serves `/fingerprint`. That handler calls `liba.fingerprint`, which calls `libb.digest`. This runs `crypto.createHash('sha256')` at line 4 of `cbench-handler-express-libb/index.js`.
- **Reachable, SHA-1:** `etag/index.js` line 46 hashes the response body. Express generates an ETag by default for every `res.send(...)`, and the app calls `res.send` in both handlers. I did not open Express's own code to confirm the `etag` call, so this rests on Express's default behaviour.
- **Unreachable, HMAC-SHA-256:** `cookie-signature/index.js` line 19 (`sign`) calls `createHmac`. Express only calls it for signed cookies, and the app never sets a cookie. The `timingSafeEqual` at line 45 is a constant-time comparison, not a hash or MAC, so I did not list it.

The top-level `libb/index.js` is the source copy of the installed `libb` package. The installed copy is what the app loads, so I did not list it separately.

```json
{"claims": [
{"component": "cbench-handler-express-libb", "file": "index.js", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"},
{"component": "etag", "file": "index.js", "lines": [46, 49], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "cookie-signature", "file": "index.js", "lines": [19, 22], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}
]}
```