I found two cryptographic uses in the dependencies, both in `libc`. `libc` is a transitive dependency, reached through `liba` and then `libb`. The inventory marks both as unreachable, so the application never calls them from its entry point.

- **`Codec.java` line 14:** `Mac.getInstance("HmacSHA256")` creates an HMAC-SHA256 object. Unreachable.
- **`Codec.java` line 15:** `new SecretKeySpec(KEY, "HmacSHA256")` builds the HMAC secret key. Unreachable.

No dependency cryptography is reachable. Both uses are symmetric (HMAC-SHA256), so neither is exposed to quantum attacks on public-key schemes.

```json
{"claims": [
{"component": "pkg:maven/org.cbench.depth3/libc@1.0.0", "file": "org/cbench/depth3/libc/Codec.java", "lines": [14, 14], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:maven/org.cbench.depth3/libc@1.0.0", "file": "org/cbench/depth3/libc/Codec.java", "lines": [15, 15], "algorithm": "HMAC-SHA256", "what": "key", "verdict": "unreachable"}
]}
```