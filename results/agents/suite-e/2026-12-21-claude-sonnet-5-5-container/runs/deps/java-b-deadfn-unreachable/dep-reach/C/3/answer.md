The application's entry point never reaches any of the cryptography in its dependencies. `Main.main` calls only `Api.checksum`, which calls `Codec.checksum`, and that is a plain XOR loop with no cryptographic call. I read the source of `Main`, `Api` and `Codec` to confirm the scanner's "unreachable" result for all three findings.

All three uses are in `libb` (reached through `liba`), in `Codec.java`:
- **HMAC-SHA256, lines 15–16:** `Codec.sign` creates the MAC with `Mac.getInstance("HmacSHA256")` on line 15 and keys it with `SecretKeySpec` on line 16. `Api.sign` calls it, but `Main` never calls `Api.sign`.
- **SHA-1, line 29:** `Codec.legacyDigest` calls `MessageDigest.getInstance("SHA-1")`. Nothing calls this method.

Neither algorithm is a post-quantum concern. A quantum computer would not break them outright, and SHA-1 is already weak on classical grounds. Since neither is reached, neither blocks the migration.

```json
{"claims": [
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [15, 15], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [16, 16], "algorithm": "HMAC-SHA256", "what": "key", "verdict": "unreachable"},
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [29, 29], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```