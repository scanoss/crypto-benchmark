The inventory lists three cryptographic uses in the dependencies. All three are in `libb` 1.0.0, which is a transitive dependency reached through `liba`. The scanner marks all three unreachable, so none is called from the application's entry point. I took that reachability from the scanner's result and did not check the call graph myself.

Unreachable uses in `org/cbench/deadfn/libb/Codec.java`:
- **Line 15:** HMAC-SHA256, created with `Mac.getInstance("HmacSHA256")`.
- **Line 16:** the HMAC-SHA256 secret key, built with `SecretKeySpec` and passed to `mac.init`. The scanner lists it as key material, and I report it as a key.
- **Line 29:** SHA-1 hash, created with `MessageDigest.getInstance("SHA-1")`.

No dependency cryptography is reachable. Neither HMAC-SHA256 nor SHA-1 is a post-quantum concern here, and the scanner reports their status as not applicable.

```json
{"claims": [
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [15, 15], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [16, 16], "algorithm": "HMAC-SHA256", "what": "key", "verdict": "unreachable"},
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [29, 29], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```