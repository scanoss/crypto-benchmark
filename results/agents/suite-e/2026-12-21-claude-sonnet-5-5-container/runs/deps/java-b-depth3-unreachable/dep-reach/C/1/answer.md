The inventory lists two cryptographic uses in the dependencies. Both are in `libc`, which the application pulls in through `liba` and then `libb`. The scanner marks both unreachable from the entry point. I did not open the source to check that myself, so the verdicts rest on the scanner's reachability analysis.

- **HMAC-SHA256:** `Codec.java` line 14 calls `Mac.getInstance("HmacSHA256")`. The scanner finds no call path to it from the entry point.
- **Secret key:** `Codec.java` line 15 builds a `SecretKeySpec` for HmacSHA256 and passes it to `mac.init`. It is unreachable for the same reason.

No dependency cryptography is reachable from the entry point.

```json
{"claims": [
{"component": "pkg:maven/org.cbench.depth3/libc@1.0.0", "file": "org/cbench/depth3/libc/Codec.java", "lines": [14, 14], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:maven/org.cbench.depth3/libc@1.0.0", "file": "org/cbench/depth3/libc/Codec.java", "lines": [15, 15], "algorithm": "HMAC-SHA256", "what": "key", "verdict": "unreachable"}
]}
```