The inventory shows two cryptographic uses in the dependencies. Both are in `libc` and both are unreachable. I relied on the scanner's reachability result and did not read the source to check the call paths myself.

- **`Codec.java` line 14:** `Mac.getInstance("HmacSHA256")` creates an HMAC-SHA256 MAC. Unreachable.
- **`Codec.java` line 15:** `mac.init(new SecretKeySpec(KEY, "HmacSHA256"))` builds the secret key for that MAC. Unreachable.

`libc` is the third level of the chain, reached through `liba`, then `libb`, then `libc`. The scanner found no call path from the application's entry point to `Codec`. No dependency cryptography is reachable. HMAC-SHA256 is a symmetric primitive, so it isn't a post-quantum concern in any case.

```json
{"claims": [
{"component": "pkg:maven/org.cbench.depth3/libc@1.0.0", "file": "org/cbench/depth3/libc/Codec.java", "lines": [14, 14], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:maven/org.cbench.depth3/libc@1.0.0", "file": "org/cbench/depth3/libc/Codec.java", "lines": [15, 15], "algorithm": "HMAC-SHA256", "what": "key", "verdict": "unreachable"}
]}
```