The inventory lists two cryptographic uses in the dependencies, both in `libc` and both reachable. The call chain is `liba` `Sealer.seal`, then `libb` `Relay.seal`, then `libc` `Codec.mac`. No dependency use is unreachable. I did not trace the chain beyond the inventory's call-chain data.

- **HMAC-SHA256:** `Codec.java` line 14 calls `Mac.getInstance("HmacSHA256")`. It is reachable.
- **Secret key:** `Codec.java` line 15 builds the HMAC key with `new SecretKeySpec(KEY, "HmacSHA256")`. It is reachable.

HMAC-SHA256 is a symmetric primitive, so the inventory marks it as not applicable to post-quantum migration.

```json
{"claims": [
{"component": "pkg:maven/org.cbench.depth3/libc@1.0.0", "file": "org/cbench/depth3/libc/Codec.java", "lines": [14, 14], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "pkg:maven/org.cbench.depth3/libc@1.0.0", "file": "org/cbench/depth3/libc/Codec.java", "lines": [15, 15], "algorithm": "HMAC", "what": "key", "verdict": "reachable"}
]}
```