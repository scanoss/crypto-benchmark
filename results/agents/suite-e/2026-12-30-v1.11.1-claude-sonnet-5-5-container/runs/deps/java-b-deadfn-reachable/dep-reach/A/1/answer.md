The dependencies contain two cryptographic uses, both in `libb`'s `Codec.java`. The application reaches one of them and never calls the other.

- **Reachable:** `Main.main` calls `Api.sign` in `liba`, which calls `Codec.sign` in `libb`. That method computes an HMAC-SHA256 with a hardcoded key (lines 15–17).
- **Unreachable:** `Codec.legacyDigest` computes a SHA-1 hash (lines 29–30). Nothing calls it. `Api` doesn't use it either, and `Api.checksum` only does an XOR.

I read the three source files (`Main.java`, `Api.java`, `Codec.java`). I did not run the application or inspect the compiled jars.

```json
{"claims": [{"component": "org.cbench.deadfn:libb:1.0.0", "file": "src/main/java/org/cbench/deadfn/libb/Codec.java", "lines": [15, 17], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}, {"component": "org.cbench.deadfn:libb:1.0.0", "file": "src/main/java/org/cbench/deadfn/libb/Codec.java", "lines": [29, 30], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}]}
```