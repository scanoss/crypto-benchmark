The application's entry point is `app/index.js`. It calls `liba.sign`, which calls `codec.sign` in `cbench-deadfn-libb`. That function computes an HMAC-SHA256, so this use is reachable.

`legacyDigest` in `cbench-deadfn-libb/codec.js` computes SHA-1. It is exported, but nothing in the application or in `liba` calls it, so this use is unreachable. `liba.checksum` and `codec.checksum` are an XOR loop and are not cryptography. I found no other cryptographic calls in the dependencies. I read the files directly and did not run the app.

```json
{"claims": [
{"component": "cbench-deadfn-libb", "file": "codec.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "cbench-deadfn-libb", "file": "codec.js", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```