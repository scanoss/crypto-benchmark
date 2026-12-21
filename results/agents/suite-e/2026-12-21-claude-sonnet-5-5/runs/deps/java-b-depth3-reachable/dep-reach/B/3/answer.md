Two cryptographic uses appear in the dependencies. The application's `Main.run` reaches both through `Sealer.seal`, then `Relay.seal`, then `Codec.mac`. No dependency use is unreachable.

- **HMAC-SHA256:** `Codec.java` line 14 calls `Mac.getInstance("HmacSHA256")`.
- **Secret key for the HMAC:** `Codec.java` line 15 builds a `SecretKeySpec` for HmacSHA256.

Both sit in `pkg:maven/org.cbench.depth3/libc@1.0.0`, a transitive dependency reached through `liba` and `libb`. Both are symmetric, so neither is quantum-vulnerable public-key cryptography.

```json
{"claims": [
{"component": "pkg:maven/org.cbench.depth3/libc@1.0.0", "file": "org/cbench/depth3/libc/Codec.java", "lines": [14, 14], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "reachable"},
{"component": "pkg:maven/org.cbench.depth3/libc@1.0.0", "file": "org/cbench/depth3/libc/Codec.java", "lines": [15, 15], "algorithm": "HMAC-SHA256", "what": "key", "verdict": "reachable"}
]}
```