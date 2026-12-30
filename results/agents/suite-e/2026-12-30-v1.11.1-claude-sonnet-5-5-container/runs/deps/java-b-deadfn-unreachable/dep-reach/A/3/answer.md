Main calls only `Api.checksum`, which calls `Codec.checksum`. That method is a plain XOR loop and does no cryptography. The cryptographic code in the dependencies is never reached from the entry point.

All three dependency uses are in `libb` (`org.cbench.deadfn:libb:1.0.0`), in `Codec.java`:
- **Lines 45–47, HMAC-SHA256: unreachable.** `Codec.sign` is only called by `Api.sign`, and nothing calls `Api.sign`.
- **Lines 59–60, SHA-1: unreachable.** `Codec.legacyDigest` has no caller at all.

`liba` itself contains no cryptography of its own.

```json
{"claims": [
{"component": "org.cbench.deadfn:libb", "file": "src/main/java/org/cbench/deadfn/libb/Codec.java", "lines": [45, 47], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "org.cbench.deadfn:libb", "file": "src/main/java/org/cbench/deadfn/libb/Codec.java", "lines": [59, 60], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```