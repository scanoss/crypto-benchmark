The inventory shows two cryptographic uses in the dependencies, and the scanner marks both as unreachable. I didn't open the source or trace the call graph myself, so "unreachable" is the scanner's verdict.

Both uses are in `org/cbench/depth3/libc/Codec.java`, in `libc@1.0.0`. That library is a transitive dependency, reached through liba and then libb.

- **Line 14:** `Mac.getInstance("HmacSHA256")` creates an HMAC-SHA256 MAC.
- **Line 15:** `new SecretKeySpec(KEY, "HmacSHA256")` builds the secret key for that MAC.

No dependency crypto is reachable from the entry point. Neither use involves a public-key algorithm, so there is no post-quantum exposure here (HMAC-SHA256 is symmetric).

```json
{"claims": [
{"component": "pkg:maven/org.cbench.depth3/libc@1.0.0", "file": "org/cbench/depth3/libc/Codec.java", "lines": [14, 14], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:maven/org.cbench.depth3/libc@1.0.0", "file": "org/cbench/depth3/libc/Codec.java", "lines": [15, 15], "algorithm": "HMAC-SHA256", "what": "key", "verdict": "unreachable"}
]}
```