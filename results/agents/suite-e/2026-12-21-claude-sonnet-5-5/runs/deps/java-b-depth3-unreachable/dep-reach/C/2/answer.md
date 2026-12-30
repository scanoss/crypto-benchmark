The inventory shows two cryptographic uses in the dependencies, and the scanner marks both as unreachable. I couldn't check that independently: my attempt to list the source files was denied, so this rests on the scanner's reachability analysis alone.

Both uses are in `libc@1.0.0`, which is a transitive dependency reached through liba → libb → libc. Both are in `org/cbench/depth3/libc/Codec.java`:

- **Line 14:** `Mac.getInstance("HmacSHA256")` creates an HMAC-SHA256 MAC.
- **Line 15:** `new SecretKeySpec(KEY, "HmacSHA256")` builds the secret key for that MAC.

No call path from the application's entry point reaches either one, so the application reaches none of the dependency cryptography. Neither use involves a public-key algorithm, so neither is a post-quantum concern.

```json
{"claims": [
{"component": "pkg:maven/org.cbench.depth3/libc@1.0.0", "file": "org/cbench/depth3/libc/Codec.java", "lines": [14, 14], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:maven/org.cbench.depth3/libc@1.0.0", "file": "org/cbench/depth3/libc/Codec.java", "lines": [15, 15], "algorithm": "HMAC-SHA256", "what": "key", "verdict": "unreachable"}
]}
```