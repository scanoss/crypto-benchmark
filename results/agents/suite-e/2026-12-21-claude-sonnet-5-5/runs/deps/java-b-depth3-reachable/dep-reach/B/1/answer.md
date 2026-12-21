The inventory lists two cryptographic uses in the dependencies. Both are in `libc`, which the application reaches through `liba` and then `libb`. The call chain for both is `Main.run`, then `Sealer.seal`, `Relay.seal` and `Codec.mac`. The inventory has no unreachable findings.

- **HMAC-SHA256:** `Codec.java` line 14 calls `Mac.getInstance("HmacSHA256")`. It is reachable.
- **HMAC key:** `Codec.java` line 15 builds a `SecretKeySpec` for the HMAC key. It is reachable.

HMAC-SHA256 is not a public-key algorithm, so the scanner marks it as not applicable for post-quantum migration.

```json
{"claims": [
{"component": "pkg:maven/org.cbench.depth3/libc@1.0.0", "file": "org/cbench/depth3/libc/Codec.java", "lines": [14, 14], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "pkg:maven/org.cbench.depth3/libc@1.0.0", "file": "org/cbench/depth3/libc/Codec.java", "lines": [15, 15], "algorithm": "HMAC", "what": "key", "verdict": "reachable"}
]}
```