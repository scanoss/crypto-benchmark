The inventory lists two cryptographic uses in the dependencies. The scanner marks both unreachable, so none of the dependency cryptography is reached from the entry point.

Both are in `org.cbench.depth3:libc:1.0.0`, in `org/cbench/depth3/libc/Codec.java`. This is a transitive dependency, pulled in through liba, then libb, then libc.

- **Line 14:** `Mac.getInstance("HmacSHA256")` creates an HMAC-SHA256 MAC. Unreachable.
- **Line 15:** `new SecretKeySpec(KEY, "HmacSHA256")` builds the HMAC secret key, passed to `mac.init`. Unreachable.

I relied on the scanner's reachability flag and did not trace the call graph myself. Nothing here involves public-key cryptography, so these two uses raise no post-quantum concern.

```json
{"claims": [
{"component": "pkg:maven/org.cbench.depth3/libc@1.0.0", "file": "org/cbench/depth3/libc/Codec.java", "lines": [14, 14], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:maven/org.cbench.depth3/libc@1.0.0", "file": "org/cbench/depth3/libc/Codec.java", "lines": [15, 15], "algorithm": "HMAC", "what": "key", "verdict": "unreachable"}
]}
```