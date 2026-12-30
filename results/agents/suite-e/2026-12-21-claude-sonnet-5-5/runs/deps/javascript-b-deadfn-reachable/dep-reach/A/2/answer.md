The application's entry point is `app/index.js`. It calls `liba.sign`, which calls `codec.sign` in `cbench-deadfn-libb`. `codec.sign` computes an HMAC-SHA-256, so that use is reachable. `liba.checksum` is never called by the app, and it is an XOR with no cryptography in it. `legacyDigest` in `libb/codec.js` computes SHA-1, but nothing calls it, so that use is unreachable.

The only cryptography in `cbench-deadfn-liba` is none: it just forwards to `libb`. I read the sources directly and did not run the code.

```json
{"claims": [
{"component": "cbench-deadfn-libb", "file": "codec.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "cbench-deadfn-libb", "file": "codec.js", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```