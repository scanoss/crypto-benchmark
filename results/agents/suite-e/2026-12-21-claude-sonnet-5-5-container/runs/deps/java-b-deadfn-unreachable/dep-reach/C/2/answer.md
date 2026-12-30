None of the cryptography in the dependencies is reachable. The application's entry point, `Main.main`, only calls `Api.checksum`. That calls `Codec.checksum`, which is a plain XOR loop with no cryptography.

The dependency `org.cbench.deadfn:libb@1.0.0` (pulled in through `liba`) has three cryptographic uses in `Codec.java`. I read the source and confirmed that no call path from `main` runs any of them:

- **HMAC-SHA256 (lines 15–16):** `Codec.sign` creates the `Mac` and the `SecretKeySpec`. The only caller is `Api.sign`, and `Main` never calls it.
- **SHA-1 (line 29):** `Codec.legacyDigest` creates the `MessageDigest`. Nothing in `liba` or the app calls it.

The `SecretKeySpec` on line 16 is key material rather than an algorithm in its own right. It is part of the HMAC use, so it gets its own claim only because the inventory lists it separately.

```json
{"claims": [
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [15, 15], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [16, 16], "algorithm": "HMAC-SHA256", "what": "key", "verdict": "unreachable"},
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [29, 29], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```