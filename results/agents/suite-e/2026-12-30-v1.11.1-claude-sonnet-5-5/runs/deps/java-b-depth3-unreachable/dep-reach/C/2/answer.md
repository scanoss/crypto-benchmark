The inventory lists two cryptographic uses in the dependencies. The scanner marks both unreachable. I didn't open the source to check the call paths myself.

Both are in `org/cbench/depth3/libc/Codec.java`. That file is in `libc@1.0.0`, which is pulled in through `liba` and then `libb`.

- **Line 14:** `Mac.getInstance("HmacSHA256")` creates an HMAC-SHA256 MAC. Unreachable.
- **Line 15:** `new SecretKeySpec(KEY, "HmacSHA256")` builds the secret key for that MAC. Unreachable.

No dependency cryptography is reachable from the application's entry point. The only crypto in the dependencies is this HMAC-SHA256 code in `libc`, and the application never calls it. HMAC-SHA256 isn't a post-quantum concern here, so nothing needs migrating.

```json
{"claims": [
{"component": "pkg:maven/org.cbench.depth3/libc@1.0.0", "file": "org/cbench/depth3/libc/Codec.java", "lines": [14, 14], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:maven/org.cbench.depth3/libc@1.0.0", "file": "org/cbench/depth3/libc/Codec.java", "lines": [15, 15], "algorithm": "HMAC-SHA256", "what": "key", "verdict": "unreachable"}
]}
```