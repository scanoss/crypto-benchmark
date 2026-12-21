The line numbers in the combined output above are offset. In `codec.js` the HMAC call is on line 5 and the SHA-1 call is on line 17. I'm taking those from the file's own layout, not from the combined listing.

The application reaches one cryptographic use in its dependencies and never calls the other.

- **Reachable:** `app/index.js` calls `liba.sign`. That calls `codec.sign` in `cbench-deadfn-libb`. That function runs `crypto.createHmac('sha256', KEY)`, which is HMAC-SHA-256, at line 5 of `codec.js`.
- **Unreachable:** `legacyDigest` in `cbench-deadfn-libb` runs `crypto.createHash('sha1')` at line 17 of `codec.js`. `liba` doesn't call it and the application never does.

`liba` itself makes no cryptographic calls, and `checksum` is a plain XOR, not cryptography.

```json
{"claims": [
{"component": "cbench-deadfn-libb", "file": "codec.js", "lines": [5, 5], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "cbench-deadfn-libb", "file": "codec.js", "lines": [17, 17], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```