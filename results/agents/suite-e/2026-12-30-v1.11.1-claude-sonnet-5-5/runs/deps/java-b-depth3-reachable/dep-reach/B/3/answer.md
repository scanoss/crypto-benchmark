The inventory lists two cryptographic uses in the application's dependencies. Both are reachable from the entry point, and none are unreachable. Both sit in `libc`, which the application reaches through `liba` and then `libb`. The call chain for both is `Sealer.seal`, then `Relay.seal`, then `Codec.mac`.

- **HMAC-SHA256:** `Codec.java` line 14 calls `Mac.getInstance("HmacSHA256")`.
- **Secret key:** `Codec.java` line 15 builds a `SecretKeySpec` for HmacSHA256 and passes it to `mac.init`.

HMAC-SHA256 is a symmetric primitive, so the scanner marks it as not applicable to the post-quantum migration. I found no public-key cryptography in the dependencies.

```json
{"claims": [
{"component": "pkg:maven/org.cbench.depth3/libc@1.0.0", "file": "org/cbench/depth3/libc/Codec.java", "lines": [14, 14], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "pkg:maven/org.cbench.depth3/libc@1.0.0", "file": "org/cbench/depth3/libc/Codec.java", "lines": [15, 15], "algorithm": "HMAC", "what": "key", "verdict": "reachable"}
]}
```