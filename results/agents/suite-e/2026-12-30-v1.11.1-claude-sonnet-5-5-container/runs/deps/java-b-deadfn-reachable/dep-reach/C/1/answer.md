The inventory lists three cryptographic uses in dependencies. All three are in `libb` (`org.cbench.deadfn:libb:1.0.0`), in `Codec.java`. I relied on the scanner's reachability results and did not open the source myself.

**Reachable**
- **HMAC-SHA256, line 15:** `Mac.getInstance("HmacSHA256")`. The scanner's call chain is `liba.Api.sign` → `libb.Codec.sign` → `Mac.getInstance`.
- **HMAC key material, line 16:** `new SecretKeySpec(KEY, "HmacSHA256")` builds the HMAC key. It is on the same `Api.sign` → `Codec.sign` path.

**Unreachable**
- **SHA-1, line 29:** `MessageDigest.getInstance("SHA-1")`. The scanner found no call path to it from the application's entry point.

```json
{"claims": [
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [15, 15], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "reachable"},
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [16, 16], "algorithm": "HMAC-SHA256", "what": "key", "verdict": "reachable"},
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [29, 29], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```