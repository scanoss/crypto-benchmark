The inventory lists two cryptographic uses in the application's dependencies. Both are in `libc` and both are unreachable. I didn't open the call chains, so "unreachable" is the scanner's verdict.

`libc` is a transitive dependency, reached through `liba` and then `libb`. Both uses are in `org/cbench/depth3/libc/Codec.java`:
- **Line 14:** `Mac.getInstance("HmacSHA256")` creates an HMAC-SHA256 MAC.
- **Line 15:** `mac.init(new SecretKeySpec(KEY, "HmacSHA256"))` builds the secret key for that MAC.

The scanner found no call path from the application's entry point to either use. No dependency cryptography was reported as reachable. HMAC-SHA256 is a symmetric primitive, so the scanner marks it as not applicable to post-quantum risk.

```json
{"claims": [
{"component": "pkg:maven/org.cbench.depth3/libc@1.0.0", "file": "org/cbench/depth3/libc/Codec.java", "lines": [14, 14], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:maven/org.cbench.depth3/libc@1.0.0", "file": "org/cbench/depth3/libc/Codec.java", "lines": [15, 15], "algorithm": "HMAC-SHA256", "what": "key", "verdict": "unreachable"}
]}
```