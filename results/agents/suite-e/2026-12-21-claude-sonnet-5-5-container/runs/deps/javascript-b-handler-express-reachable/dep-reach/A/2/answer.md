Three dependency files in `app/node_modules` make cryptographic calls. Two of them are reached from the entry point `app/index.js`, and one is never called. I read the source but did not run the application. The only runtime evidence is `run.txt`, which holds a 200 status and a SHA-256 hex string.

- **`cbench-handler-express-libb/index.js`, line 4 (SHA-256): reachable.**
  - `app/index.js` calls `liba.fingerprint`, which calls `libb.digest`.
  - `digest` runs `crypto.createHash('sha256')`.
  - The `/fingerprint` route runs this on every request.
- **`etag/index.js`, lines 46–49 (SHA-1): reachable.**
  - Express's `res.send` generates a weak ETag by default, and the call path goes through `etag`.
  - The app's `health` and `fingerprint` handlers both call `res.send` with a non-empty string.
  - The hash is non-security (HTTP caching only).
- **`cookie-signature/index.js`, lines 19–23 (HMAC-SHA-256): unreachable.**
  - Express only calls `sign` from `res.cookie`, at `express/lib/response.js:762`, and only for signed cookies.
  - The app never calls `res.cookie`.
- **`cookie-signature/index.js`, lines 38–46: unreachable.**
  - The `unsign` function calls `sign` again and then `timingSafeEqual`.
  - The only caller of `unsign` is Express's cookie parsing, which the app doesn't use.
  - I listed this as one HMAC claim at lines 40–45, where it recomputes the signature, and left the comparison itself out as it is not a separate algorithm.

A grep of the other installed packages found no other cryptographic calls.

```json
{"claims": [
{"component": "cbench-handler-express-libb", "file": "index.js", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"},
{"component": "etag", "file": "index.js", "lines": [46, 49], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "cookie-signature", "file": "index.js", "lines": [19, 23], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "cookie-signature", "file": "index.js", "lines": [40, 45], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}
]}
```