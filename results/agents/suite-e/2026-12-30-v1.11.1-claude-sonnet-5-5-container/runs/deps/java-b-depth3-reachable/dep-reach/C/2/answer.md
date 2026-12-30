The inventory lists two cryptographic uses in the dependencies. Both are in `org/cbench/depth3/libc/Codec.java`, in `libc@1.0.0`, and both are reachable. I didn't open the source myself, so this rests on the inventory's call chains.

The chain is `liba` `Sealer.seal`, then `libb` `Relay.seal`, then `libc` `Codec.mac`. `liba` and `libb` are the dependency path to `libc`. The scanner gives the application's call into `Sealer.seal` as the reachable entry, but I didn't check it.

- **Line 14:** `Mac.getInstance("HmacSHA256")` creates an HMAC-SHA256 MAC. It is reachable.
- **Line 15:** `new SecretKeySpec(KEY, "HmacSHA256")` builds the HMAC secret key. It is reachable.

The inventory found no unreachable cryptography in the dependencies. HMAC-SHA256 is a symmetric primitive, so it isn't affected by the post-quantum migration.

```json
{"claims": [
{"component": "pkg:maven/org.cbench.depth3/libc@1.0.0", "file": "org/cbench/depth3/libc/Codec.java", "lines": [14, 14], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "reachable"},
{"component": "pkg:maven/org.cbench.depth3/libc@1.0.0", "file": "org/cbench/depth3/libc/Codec.java", "lines": [15, 15], "algorithm": "HMAC-SHA256", "what": "key", "verdict": "reachable"}
]}
```