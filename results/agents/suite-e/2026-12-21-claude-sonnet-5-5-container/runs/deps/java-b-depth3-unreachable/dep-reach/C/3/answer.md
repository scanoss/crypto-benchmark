Both findings are marked unreachable by the scanner. I did not check this against the source or the call graph myself.

Both are in `org/cbench/depth3/libc/Codec.java`, in libc. The dependency chain is liba → libb → libc.

- **Line 14:** `Mac.getInstance("HmacSHA256")` creates an HMAC-SHA256 MAC. The scanner reports no call path from the application's entry point.
- **Line 15:** `new SecretKeySpec(KEY, "HmacSHA256")` builds the HMAC secret key. The scanner reports no call path to it either.

The inventory lists no other cryptographic use in any dependency, and so no reachable cryptography.

```json
{"claims": [
{"component": "pkg:maven/org.cbench.depth3/libc@1.0.0", "file": "org/cbench/depth3/libc/Codec.java", "lines": [14, 14], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:maven/org.cbench.depth3/libc@1.0.0", "file": "org/cbench/depth3/libc/Codec.java", "lines": [15, 15], "algorithm": "HMAC-SHA256", "what": "key", "verdict": "unreachable"}
]}
```