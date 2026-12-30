The inventory lists two cryptographic uses in the dependencies. Both are in `libc`, which the application reaches through `liba` and then `libb`. The scanner marks both as unreachable, so the application never calls any dependency cryptography from its entry point.

- **Unreachable:** `Codec.java` line 14 calls `Mac.getInstance("HmacSHA256")`, which computes an HMAC-SHA256.
- **Unreachable:** `Codec.java` line 15 builds a `SecretKeySpec` for the HMAC key.

I relied on the scanner's reachability flag and didn't trace the call path myself.

```json
{"claims": [
{"component": "pkg:maven/org.cbench.depth3/libc@1.0.0", "file": "org/cbench/depth3/libc/Codec.java", "lines": [14, 14], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:maven/org.cbench.depth3/libc@1.0.0", "file": "org/cbench/depth3/libc/Codec.java", "lines": [15, 15], "algorithm": "HMAC-SHA256", "what": "key", "verdict": "unreachable"}
]}
```