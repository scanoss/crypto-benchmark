The scanner marked all three findings unreachable, but one of them is reachable. I checked the application code and the Express source to confirm.

- **etag@1.8.1 (SHA-1), `index.js` lines 46–47: reachable.** The entry point serves `/health` with `res.send('ok')`. Express's `res.send` generates a weak ETag by default, and that goes through `etag`, which calls `crypto.createHash('sha1')`.
- **cookie-signature@1.2.2 (HMAC-SHA-256), `index.js` lines 19–20: unreachable.** Express only calls `sign` from `res.cookie` when the `signed` option is set. The app never sets cookies.
- **cbench-handler-express-libb@1.0.0 (SHA-256), `index.js` line 4: unreachable.** It is called only through `liba.fingerprint`, and that is called only from the `fingerprint` handler. The app never registers that handler as a route, so `/fingerprint` returns 404 (this matches `run.txt`).

```json
{"claims": [
{"component": "pkg:npm/etag@1.8.1", "file": "index.js", "lines": [46, 47], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "pkg:npm/cookie-signature@1.2.2", "file": "index.js", "lines": [19, 20], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:npm/cbench-handler-express-libb@1.0.0", "file": "index.js", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"}
]}
```