None of the cryptography in the dependencies is reachable from the application's entry point. All three uses are in `libb`'s `Codec.java`.

- `Main.main` calls only `Api.checksum`, which calls `Codec.checksum`. That method is a plain XOR loop and does no cryptography.
- `Codec.sign` is the HMAC-SHA256 code, and `Api.sign` wraps it. Nothing calls `Api.sign`, so it is unreachable.
- `Codec.legacyDigest` is the SHA-1 digest, and nothing in `liba` or the application calls it, so it is unreachable.

Line 16 is the `SecretKeySpec` that keys the HMAC. I listed it as a separate "key" claim, since it is a cryptographic object created inside `sign`.

```json
{"claims": [
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [15, 15], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [16, 16], "algorithm": "HMAC-SHA256", "what": "key", "verdict": "unreachable"},
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [29, 29], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```