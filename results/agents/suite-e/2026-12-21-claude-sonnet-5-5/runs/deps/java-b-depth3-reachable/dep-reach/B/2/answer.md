The inventory has two findings. Both are in one dependency, `pkg:maven/org.cbench.depth3/libc@1.0.0`, in `org/cbench/depth3/libc/Codec.java`. The application reaches both from its entry point. The scanner found no cryptography in the dependencies that the application never calls.

The call chain for both is `Main.run` → `liba.Sealer.seal` → `libb.Relay.seal` → `libc.Codec.mac`. The dependency path is liba → libb → libc, so libc is a transitive dependency.

- **Line 14:** `Mac.getInstance("HmacSHA256")` creates an HMAC-SHA256 MAC.
- **Line 15:** `mac.init(new SecretKeySpec(KEY, "HmacSHA256"))` builds the HMAC secret key. I recorded it as a `key` claim, since a secret-key object is created there.

I relied only on the scanner's inventory and did not read the source files.

```json
{"claims": [
{"component": "pkg:maven/org.cbench.depth3/libc@1.0.0", "file": "org/cbench/depth3/libc/Codec.java", "lines": [14, 14], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "pkg:maven/org.cbench.depth3/libc@1.0.0", "file": "org/cbench/depth3/libc/Codec.java", "lines": [15, 15], "algorithm": "HMAC", "what": "key", "verdict": "reachable"}
]}
```