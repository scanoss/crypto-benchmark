The application's entry point, `app/index.js`, calls `liba.sign`. That calls `codec.sign` in `cbench-deadfn-libb`, which runs an HMAC-SHA256. So that use is reachable.

`legacyDigest` in the same file computes a SHA-1 hash. Nothing in the app or in `liba` calls it, so it is unreachable. `liba` has no cryptography of its own. `checksum` is an XOR loop, not cryptography.

I read the installed copies under `app/node_modules`. The installed `liba` is identical to the source in `liba/`.

```json
{"claims": [
{"component": "cbench-deadfn-libb", "file": "codec.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "cbench-deadfn-libb", "file": "codec.js", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```