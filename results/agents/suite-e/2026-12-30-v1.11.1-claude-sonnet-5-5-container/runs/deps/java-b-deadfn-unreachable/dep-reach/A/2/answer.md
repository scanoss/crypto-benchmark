I read the application's entry point and the source of its two dependencies, `liba` and `libb`. `libb` contains two cryptographic uses, and the application reaches neither.

The only path from `Main.main` is `Api.checksum`, which calls `Codec.checksum`. That method is a plain XOR loop and does no cryptography.

- **HMAC-SHA256, unreachable:** `Codec.sign` in `libb` (lines 45–47) computes the MAC. `Api.sign` in `liba` calls it, but nothing in `Main` calls `Api.sign`.
- **SHA-1, unreachable:** `Codec.legacyDigest` in `libb` (lines 59–60) computes the digest. Nothing calls it, not even `liba`.

I judged reachability from the source alone and did not run the application. The classpath holds only these two dependencies. The files are the `libb` source, so the paths are relative to that dependency's root.

```json
{"claims": [
{"component": "org.cbench.deadfn:libb", "file": "src/main/java/org/cbench/deadfn/libb/Codec.java", "lines": [45, 47], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "org.cbench.deadfn:libb", "file": "src/main/java/org/cbench/deadfn/libb/Codec.java", "lines": [59, 60], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```