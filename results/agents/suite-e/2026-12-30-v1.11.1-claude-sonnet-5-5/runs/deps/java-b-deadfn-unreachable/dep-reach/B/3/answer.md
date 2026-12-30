The inventory lists three cryptographic uses in dependencies, and none of them is reachable from the application's entry point. All three are in `org/cbench/deadfn/libb/Codec.java`, in the transitive dependency `libb@1.0.0`, which the application gets through `liba`. The scanner marked each one unreachable. I didn't check that against the code myself.

- **HMAC-SHA256, line 15:** `Mac.getInstance("HmacSHA256")`.
- **HMAC key, line 16:** `SecretKeySpec` creates the key for the HMAC.
- **SHA-1, line 29:** `MessageDigest.getInstance("SHA-1")`. SHA-1 is weak, but it is never called, so it poses no live risk.

Nothing in the dependencies reaches cryptography from the entry point, so no post-quantum migration work is needed for them. None of the three uses is public-key cryptography.

```json
{"claims": [
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [15, 15], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [16, 16], "algorithm": "HMAC-SHA256", "what": "key", "verdict": "unreachable"},
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [29, 29], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```