Main calls only `Api.checksum`, which calls `Codec.checksum`. That method is a plain XOR loop and does no cryptography. The other two cryptographic uses in `libb` are never called from `Main`.

- **Unreachable:** `Codec.sign` (lines 15–17) computes an HMAC-SHA256. `Api.sign` calls it, but nothing calls `Api.sign` from `Main`.
- **Unreachable:** `Codec.legacyDigest` (lines 29–30) computes a SHA-1 digest. Nothing calls it.

I read the source of `app`, `liba` and `libb`. I didn't check the compiled jars or run the application. `liba` and `libb` are the application's only dependencies, so the claims below cover both.

```json
{"claims": [
{"component": "org.cbench.deadfn:libb", "file": "src/main/java/org/cbench/deadfn/libb/Codec.java", "lines": [15, 17], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "org.cbench.deadfn:libb", "file": "src/main/java/org/cbench/deadfn/libb/Codec.java", "lines": [29, 30], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```