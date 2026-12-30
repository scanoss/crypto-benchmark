The inventory lists three cryptographic uses in dependencies, all in `org/cbench/deadfn/libb/Codec.java` (component `libb@1.0.0`, pulled in through `liba@1.0.0`). I relied on the scanner's reachability results and did not open the source myself.

**Reachable.** Both are on the call path `Api.sign` → `Codec.sign`, which the scanner traces from the application's `main` entry point.
- Line 15: `Mac.getInstance("HmacSHA256")` creates an HMAC-SHA256 MAC.
- Line 16: `new SecretKeySpec(KEY, "HmacSHA256")` creates the HMAC secret key.

**Unreachable.**
- Line 29: `MessageDigest.getInstance("SHA-1")` is a SHA-1 hash. The scanner found no call path to it from the entry point.

None of these use public-key algorithms, so there is no post-quantum exposure here. The SHA-1 use is dead code in this application.

```json
{"claims": [
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [15, 15], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "reachable"},
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [16, 16], "algorithm": "HMAC-SHA256", "what": "key", "verdict": "reachable"},
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [29, 29], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```