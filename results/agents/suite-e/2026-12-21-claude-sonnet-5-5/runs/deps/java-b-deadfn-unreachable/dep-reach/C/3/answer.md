Main only calls `Api.checksum`, which calls `Codec.checksum`. That is a plain XOR loop with no cryptography. `Codec.sign` is reachable from `Api.sign`, but `Main` never calls `Api.sign`. Nothing calls `Codec.legacyDigest`. All three cryptographic uses in the dependencies are therefore unreachable, which matches the scanner's reachability results. They are all in `libb`, which the app pulls in through `liba`.

- **HMAC-SHA256, `Codec.java` line 15:** `Mac.getInstance("HmacSHA256")` in `Codec.sign`. Unreachable.
- **HMAC key, `Codec.java` line 16:** the `SecretKeySpec` built from the hardcoded key for that HMAC. Unreachable.
- **SHA-1, `Codec.java` line 29:** `MessageDigest.getInstance("SHA-1")` in `Codec.legacyDigest`. Unreachable.

```json
{"claims": [
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [15, 15], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [16, 16], "algorithm": "HMAC", "what": "key", "verdict": "unreachable"},
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [29, 29], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```