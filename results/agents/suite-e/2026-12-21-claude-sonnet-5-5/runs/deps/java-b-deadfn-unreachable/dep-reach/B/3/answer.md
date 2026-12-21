The inventory shows three cryptographic uses in the dependencies. All three are in `libb` 1.0.0, which the application gets through `liba`. The scanner marks all three unreachable, so no call path from the entry point runs them. I didn't trace the call paths myself. The verdicts are the scanner's.

No dependency cryptography is reachable. The three unreachable uses are:
- **HMAC-SHA256:** `Mac.getInstance("HmacSHA256")` at `Codec.java` line 15.
- **HMAC key:** `SecretKeySpec` built for that HMAC at line 16.
- **SHA-1:** `MessageDigest.getInstance("SHA-1")` at line 29.

None of the three is public-key cryptography, so none is exposed to a quantum attack in the way RSA or ECDH would be. SHA-1 is weak on classical grounds, but it is never called.

```json
{"claims": [
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [15, 15], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [16, 16], "algorithm": "HMAC", "what": "key", "verdict": "unreachable"},
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [29, 29], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```