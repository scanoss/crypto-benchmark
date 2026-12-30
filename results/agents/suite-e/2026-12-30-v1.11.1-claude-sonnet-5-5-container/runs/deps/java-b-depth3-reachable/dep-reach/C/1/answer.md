The inventory lists two cryptographic uses in the dependencies. Both are in `libc` and both are reachable. I took the reachability and call chains from the scanner's output. I didn't open the source files to check them.

Both uses are in `org/cbench/depth3/libc/Codec.java`. The call path is `liba.Sealer.seal`, then `libb.Relay.seal`, then `libc.Codec.mac`.

- **Line 14:** `Mac.getInstance("HmacSHA256")` creates an HMAC-SHA256 MAC.
- **Line 15:** `new SecretKeySpec(KEY, "HmacSHA256")` builds the secret key for that MAC.

The inventory found no unreachable cryptography in the dependencies.

```json
{"claims": [
{"component": "pkg:maven/org.cbench.depth3/libc@1.0.0", "file": "org/cbench/depth3/libc/Codec.java", "lines": [14, 14], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "reachable"},
{"component": "pkg:maven/org.cbench.depth3/libc@1.0.0", "file": "org/cbench/depth3/libc/Codec.java", "lines": [15, 15], "algorithm": "HMAC-SHA256", "what": "key", "verdict": "reachable"}
]}
```