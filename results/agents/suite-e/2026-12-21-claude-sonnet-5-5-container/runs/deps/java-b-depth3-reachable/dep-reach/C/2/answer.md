The inventory lists two cryptographic uses in the dependencies, and both are reachable from the entry point. It lists no unreachable ones. Both are in `libc` 1.0.0, which the application reaches through `liba` and then `libb`. I read this from the scanner's inventory and did not open the source files.

The call path for both is `Main.run`, then `Sealer.seal` in `liba`, then `Relay.seal` in `libb`, then `Codec.mac` in `libc`.

- **HMAC-SHA256:** `Codec.java` line 14 calls `Mac.getInstance("HmacSHA256")`.
- **Secret key:** `Codec.java` line 15 builds the HMAC key with `new SecretKeySpec(KEY, "HmacSHA256")`.

Neither use is public-key cryptography, so neither is affected by a post-quantum migration.

```json
{"claims": [
{"component": "pkg:maven/org.cbench.depth3/libc@1.0.0", "file": "org/cbench/depth3/libc/Codec.java", "lines": [14, 14], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "reachable"},
{"component": "pkg:maven/org.cbench.depth3/libc@1.0.0", "file": "org/cbench/depth3/libc/Codec.java", "lines": [15, 15], "algorithm": "HMAC-SHA256", "what": "key", "verdict": "reachable"}
]}
```