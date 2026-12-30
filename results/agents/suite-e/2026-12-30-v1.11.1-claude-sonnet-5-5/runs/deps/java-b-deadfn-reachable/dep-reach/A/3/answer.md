The application's entry point is `Main.main`. It calls `Api.sign` in `liba`, which calls `Codec.sign` in `libb`. `libb` is a transitive dependency.

- **Reachable:** `Codec.sign` computes HMAC-SHA256 with `Mac.getInstance("HmacSHA256")`, `mac.init` and `mac.doFinal`, at lines 45–47. I report it as one use, spanning those lines.
- **Unreachable:** `Codec.legacyDigest` computes SHA-1 at lines 59–60. Nothing calls it, neither `Api` nor `Main`.
- **Not a cryptographic use:** `Codec.checksum` is a plain XOR loop. `Api.checksum` only wraps it, and `Main` doesn't call either.

I read the source files for all three modules and didn't run anything. The path from `Main.main` to `Codec.sign` is a direct chain of calls with no reflection.

```json
{"claims": [
{"component": "org.cbench.deadfn:libb", "file": "src/main/java/org/cbench/deadfn/libb/Codec.java", "lines": [45, 47], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "org.cbench.deadfn:libb", "file": "src/main/java/org/cbench/deadfn/libb/Codec.java", "lines": [59, 60], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```