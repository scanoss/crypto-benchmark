The inventory lists two cryptographic uses in the dependencies. Both are in `org.cbench.depth3:libc@1.0.0`, in `Codec.java`, and the scanner marks both as reachable. I did not open the source myself, so this relies on the scanner's call chains.

Both uses share one call chain: `liba.Sealer.seal` calls `libb.Relay.seal`, which calls `libc.Codec.mac`. The dependency path is liba → libb → libc.

- **Line 14:** `Mac.getInstance("HmacSHA256")` creates an HMAC-SHA256 MAC. It is reachable.
- **Line 15:** `new SecretKeySpec(KEY, "HmacSHA256")` builds the HMAC secret key. It is reachable.

No dependency crypto was found that the application never calls.

Both uses are symmetric HMAC-SHA256, so the scanner marks them as not applicable to post-quantum migration.

```json
{"claims": [
{"component": "pkg:maven/org.cbench.depth3/libc@1.0.0", "file": "org/cbench/depth3/libc/Codec.java", "lines": [14, 14], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "reachable"},
{"component": "pkg:maven/org.cbench.depth3/libc@1.0.0", "file": "org/cbench/depth3/libc/Codec.java", "lines": [15, 15], "algorithm": "HMAC-SHA256", "what": "key", "verdict": "reachable"}
]}
```