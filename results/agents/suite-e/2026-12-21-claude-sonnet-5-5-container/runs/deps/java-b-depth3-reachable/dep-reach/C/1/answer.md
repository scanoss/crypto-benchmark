The inventory lists two cryptographic uses in the dependencies. The scanner marks both as reachable from the entry point. I did not check the source files myself. Both are in `org/cbench/depth3/libc/Codec.java`, in `libc`, which is a transitive dependency (`liba` → `libb` → `libc`).

The call chain for both is `Main.run` → `Sealer.seal` (liba) → `Relay.seal` (libb) → `Codec.mac` (libc).

- **Line 14:** `Mac.getInstance("HmacSHA256")` computes an HMAC-SHA256 tag. It is reachable.
- **Line 15:** `new SecretKeySpec(KEY, "HmacSHA256")` builds the secret key for that HMAC. It is reachable.

The inventory has no unreachable findings, so I found no cryptography in the dependencies that the application never calls. HMAC-SHA256 is a symmetric primitive, so it isn't a quantum-migration concern.

```json
{"claims": [
{"component": "pkg:maven/org.cbench.depth3/libc@1.0.0", "file": "org/cbench/depth3/libc/Codec.java", "lines": [14, 14], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "reachable"},
{"component": "pkg:maven/org.cbench.depth3/libc@1.0.0", "file": "org/cbench/depth3/libc/Codec.java", "lines": [15, 15], "algorithm": "HMAC-SHA256", "what": "key", "verdict": "reachable"}
]}
```