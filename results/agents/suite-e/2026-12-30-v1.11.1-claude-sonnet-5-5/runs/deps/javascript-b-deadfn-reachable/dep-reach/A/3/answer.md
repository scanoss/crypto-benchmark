The application's entry point (`app/index.js`) reaches one of the two cryptographic uses in its dependencies. It calls `liba.sign`, which calls `codec.sign` in `cbench-deadfn-libb`. That function computes an HMAC-SHA-256 with `crypto.createHmac`, so it is reachable.

The other use is `legacyDigest` in the same file, which computes SHA-1 with `crypto.createHash`. Nothing calls it. `liba` never references it, and the app only calls `liba.sign`. It is unreachable. `liba` has no cryptographic calls of its own, and `checksum` is a plain XOR, not cryptography.

I could not run shell commands here, so I read the three source files directly. I did not check `package-lock.json`, so I can't confirm those are the only installed dependencies.

```json
{"claims": [
{"component": "cbench-deadfn-libb", "file": "codec.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "cbench-deadfn-libb", "file": "codec.js", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```