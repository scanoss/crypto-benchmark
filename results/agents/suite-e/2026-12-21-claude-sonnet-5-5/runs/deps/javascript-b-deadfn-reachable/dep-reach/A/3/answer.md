I found two cryptographic uses in the dependencies, both in `cbench-deadfn-libb`. One is reachable from the entry point and one is not.

- **Reachable:** `app/index.js` calls `liba.sign`. That calls `codec.sign` in `cbench-deadfn-libb/codec.js`, which computes an HMAC-SHA256 on line 6.
- **Unreachable:** `legacyDigest` in the same file computes a SHA-1 hash on line 18. It is exported, but nothing in the application or in `cbench-deadfn-liba` calls it.

`checksum` is not cryptographic, because it is only an XOR loop. I read the files directly and did not run the application.

```json
{"claims": [
{"component": "cbench-deadfn-libb", "file": "codec.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "cbench-deadfn-libb", "file": "codec.js", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```