Two uses in the dependencies, both in `libb`'s `Codec.java`. Only one of them is reachable from the entry point.

- **Reachable:** `Main.main` calls `Api.sign` in `liba`. That calls `Codec.sign` in `libb`, which computes HMAC-SHA256 (`Mac.getInstance("HmacSHA256")`, lines 45–47).
- **Unreachable:** `Codec.legacyDigest` computes SHA-1 (`MessageDigest.getInstance("SHA-1")`, lines 59–60). Nothing in `Main` or `liba` calls it.

`Api.checksum` calls `Codec.checksum`, which is an XOR loop and not cryptography, so I left it out. `liba/Api.java` has no cryptographic calls of its own. I read the source files only. I did not decompile the jars.

```json
{"claims": [
{"component": "org.cbench.deadfn:libb", "file": "src/main/java/org/cbench/deadfn/libb/Codec.java", "lines": [45, 47], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "org.cbench.deadfn:libb", "file": "src/main/java/org/cbench/deadfn/libb/Codec.java", "lines": [59, 60], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```