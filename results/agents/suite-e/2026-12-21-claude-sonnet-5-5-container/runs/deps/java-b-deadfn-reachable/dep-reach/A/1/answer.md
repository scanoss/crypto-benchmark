The application reaches one cryptographic use in its dependencies and never calls another.

- **Reachable:** `Main.main` calls `Api.sign` in `liba`. That calls `Codec.sign` in `libb`, which computes HMAC-SHA256 at lines 45–47. I counted the `Mac.getInstance`, `mac.init` and `mac.doFinal` calls as one use.
- **Unreachable:** `Codec.legacyDigest` in `libb` computes SHA-1 at lines 59–60. Nothing in the application or in `liba` calls it.
- **Not cryptography:** `Codec.checksum` is a plain XOR loop, so I didn't report it. `Api.checksum` is also never called.

I read the source files only. I didn't inspect the compiled jars.

```json
{"claims": [
{"component": "org.cbench.deadfn:libb", "file": "src/main/java/org/cbench/deadfn/libb/Codec.java", "lines": [45, 47], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "org.cbench.deadfn:libb", "file": "src/main/java/org/cbench/deadfn/libb/Codec.java", "lines": [59, 60], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```