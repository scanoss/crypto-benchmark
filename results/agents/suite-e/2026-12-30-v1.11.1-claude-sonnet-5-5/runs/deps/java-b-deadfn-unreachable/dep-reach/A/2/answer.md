The application's `main` calls only `Api.checksum`, which calls `Codec.checksum`. That method is a plain XOR loop and does no cryptography. Both cryptographic uses are in the transitive dependency `libb` (`Codec.java`), and neither is reached from `main`:

- **HMAC-SHA256, lines 45–47 of `Codec.sign`:** `Api.sign` in `liba` calls it, but nothing calls `Api.sign` from `main`. It is unreachable.
- **SHA-1, lines 59–60 of `Codec.legacyDigest`:** nothing calls it at all. It is unreachable.

`liba` has no cryptography of its own. The paths are relative to the `libb` source root. I read the source only and did not run the application.

```json
{"claims": [
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "src/main/java/org/cbench/deadfn/libb/Codec.java", "lines": [45, 47], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "src/main/java/org/cbench/deadfn/libb/Codec.java", "lines": [59, 60], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```