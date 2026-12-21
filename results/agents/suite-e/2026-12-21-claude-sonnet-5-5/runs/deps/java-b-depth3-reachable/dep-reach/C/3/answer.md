Both findings in the dependencies are reachable from the application's entry point. Both are in `org/cbench/depth3/libc/Codec.java`, in `libc`, which is the third level of the dependency chain (liba → libb → libc). I used the scanner's inventory and did not open the source files myself. The call chain is `Main.run` → `Sealer.seal` (liba) → `Relay.seal` (libb) → `Codec.mac` (libc).

- **Line 14:** `Mac.getInstance("HmacSHA256")` creates an HMAC-SHA256 MAC. This is a symmetric, hash-based primitive, so it isn't a post-quantum concern.
- **Line 15:** `new SecretKeySpec(KEY, "HmacSHA256")` builds the secret key for that MAC. It is part of the same operation.

The scanner found no unreachable cryptography in the dependencies.

```json
{"claims": [
{"component": "pkg:maven/org.cbench.depth3/libc@1.0.0", "file": "org/cbench/depth3/libc/Codec.java", "lines": [14, 14], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "reachable"},
{"component": "pkg:maven/org.cbench.depth3/libc@1.0.0", "file": "org/cbench/depth3/libc/Codec.java", "lines": [15, 15], "algorithm": "HMAC-SHA256", "what": "key", "verdict": "reachable"}
]}
```