The inventory lists two cryptographic uses in the dependencies. Both are in `libc` and both are reachable from the entry point. The scanner found no unreachable uses. I took this from the inventory only and did not open the source files.

The call path for both is `Main.run` → `liba.Sealer.seal` → `libb.Relay.seal` → `libc.Codec.mac`. `libc` is a transitive dependency, reached through `liba` and then `libb`.

- **`Codec.java` line 14:** `Mac.getInstance("HmacSHA256")` creates an HMAC-SHA256 MAC. HMAC-SHA256 is not a post-quantum concern.
- **`Codec.java` line 15:** `new SecretKeySpec(KEY, "HmacSHA256")` builds the secret key for that MAC. This is symmetric key material.

```json
{"claims": [
{"component": "pkg:maven/org.cbench.depth3/libc@1.0.0", "file": "org/cbench/depth3/libc/Codec.java", "lines": [14, 14], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "reachable"},
{"component": "pkg:maven/org.cbench.depth3/libc@1.0.0", "file": "org/cbench/depth3/libc/Codec.java", "lines": [15, 15], "algorithm": "HMAC-SHA256", "what": "key", "verdict": "reachable"}
]}
```