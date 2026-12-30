The application's dependencies contain two cryptographic uses, both in libb's `Codec.java`. The application reaches one of them and never calls the other.

- **Reachable, HMAC-SHA256 (lines 45–47):** `Main.main` calls `Api.sign`, and `Api.sign` calls `Codec.sign`. That method builds a `Mac` for "HmacSHA256", initializes it with a hardcoded key, and computes the MAC. I read this from source only and did not run the application.
- **Unreachable, SHA-1 (lines 59–60):** `Codec.legacyDigest` hashes with `MessageDigest` "SHA-1". Nothing calls it. `Api` doesn't expose it, and `Main` only calls `Api.sign`.

`Codec.checksum` is an XOR loop, not cryptography, so I left it out. liba has no cryptographic calls of its own. I assumed libb's sources match the compiled jars the classpath uses, and I did not decompile them to check.

```json
{"claims": [
{"component": "org.cbench.deadfn:libb", "file": "src/main/java/org/cbench/deadfn/libb/Codec.java", "lines": [45, 47], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "org.cbench.deadfn:libb", "file": "src/main/java/org/cbench/deadfn/libb/Codec.java", "lines": [59, 60], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```