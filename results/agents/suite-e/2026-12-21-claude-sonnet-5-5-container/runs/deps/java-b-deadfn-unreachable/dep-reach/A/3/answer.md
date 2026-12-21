Main calls only `Api.checksum`, which calls `Codec.checksum`, an XOR loop with no cryptography. Neither `Codec.sign` nor `Codec.legacyDigest` is reachable from `main`. All three claims below are in libb, which is the only dependency with cryptographic calls. liba has none of its own: it only forwards to libb.

- **HMAC-SHA256** in `Codec.sign` (lines 45–47): **unreachable**. `Api.sign` calls it, but nothing in the application calls `Api.sign`.
- **SHA-1** in `Codec.legacyDigest` (lines 59–60): **unreachable**. Nothing calls it at all.

I read the source files and did not run the application.

```json
{"claims": [
{"component": "org.cbench.deadfn:libb", "file": "src/main/java/org/cbench/deadfn/libb/Codec.java", "lines": [45, 47], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "org.cbench.deadfn:libb", "file": "src/main/java/org/cbench/deadfn/libb/Codec.java", "lines": [59, 60], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```