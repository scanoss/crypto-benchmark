The inventory lists two cryptographic uses in the dependencies. Both are in `libc` 1.0.0, which is a transitive dependency reached through `liba` and then `libb`. The scanner marks both as unreachable, meaning it found no call path from the application's entry point. I did not check that independently.

- **`org/cbench/depth3/libc/Codec.java`, line 14:** `Mac.getInstance("HmacSHA256")` creates an HMAC-SHA256 MAC. It is unreachable.
- **`org/cbench/depth3/libc/Codec.java`, line 15:** `new SecretKeySpec(KEY, "HmacSHA256")` builds the HMAC secret key. It is unreachable.

No dependency cryptography is reachable from the entry point.

```json
{"claims": [
{"component": "pkg:maven/org.cbench.depth3/libc@1.0.0", "file": "org/cbench/depth3/libc/Codec.java", "lines": [14, 14], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:maven/org.cbench.depth3/libc@1.0.0", "file": "org/cbench/depth3/libc/Codec.java", "lines": [15, 15], "algorithm": "HMAC-SHA256", "what": "key", "verdict": "unreachable"}
]}
```