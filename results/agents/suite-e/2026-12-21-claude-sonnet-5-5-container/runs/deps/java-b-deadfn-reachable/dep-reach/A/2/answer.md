The application's entry point, `Main.main`, reaches one cryptographic use in its dependencies. That use is HMAC-SHA256 in `libb`. A second use, a SHA-1 digest in the same library, is never called.

- **Reachable:** `Main.main` calls `Api.sign` in `liba`. That calls `Codec.sign` in `libb`, which computes HMAC-SHA256 with a hardcoded key (`Codec.java` lines 45–47).
- **Unreachable:** `Codec.legacyDigest` computes SHA-1 (`Codec.java` lines 59–60). No code in the application or in `liba` calls it. `Codec.checksum` is also never called from the entry point, and it is a plain XOR rather than cryptography, so it is not listed.

I read the source files only. The file paths below are relative to each dependency's root, under `src/main/java/org/cbench/deadfn/libb/`.

```json
{"claims": [
{"component": "org.cbench.deadfn:libb", "file": "src/main/java/org/cbench/deadfn/libb/Codec.java", "lines": [45, 47], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "org.cbench.deadfn:libb", "file": "src/main/java/org/cbench/deadfn/libb/Codec.java", "lines": [59, 60], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```