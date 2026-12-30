The inventory lists two cryptographic uses in the application's dependencies. Both are in `libc` 1.0.0, and the scanner marks both unreachable. `libc` is a transitive dependency, reached through `liba` and then `libb`. No call path from the application's entry point runs either use. I took this from the scanner's reachability field and did not check the call graph myself.

- **`Codec.java` line 14:** `Mac.getInstance("HmacSHA256")` creates an HMAC-SHA256 MAC. It is unreachable.
- **`Codec.java` line 15:** `new SecretKeySpec(KEY, "HmacSHA256")` builds the secret key for that MAC. It is unreachable.

No dependency cryptography is reachable from the entry point. HMAC-SHA256 is a symmetric primitive, so it isn't a quantum-vulnerable public-key use, and the scanner marks both findings as not applicable for post-quantum status.

```json
{"claims": [
{"component": "pkg:maven/org.cbench.depth3/libc@1.0.0", "file": "org/cbench/depth3/libc/Codec.java", "lines": [14, 14], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:maven/org.cbench.depth3/libc@1.0.0", "file": "org/cbench/depth3/libc/Codec.java", "lines": [15, 15], "algorithm": "HMAC-SHA256", "what": "key", "verdict": "unreachable"}
]}
```