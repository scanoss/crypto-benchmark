The inventory lists three cryptographic uses in the dependencies, all in `libb@1.0.0`. `libb` is pulled in through `liba`. The scanner marks all three unreachable, so I found no call path from the entry point to any of them. I did not check this beyond the scanner's reachability flag. The application itself has no findings.

- **Unreachable, HMAC-SHA256:** `Mac.getInstance("HmacSHA256")` at `Codec.java` line 15.
- **Unreachable, secret key:** `SecretKeySpec` for the HMAC key at `Codec.java` line 16.
- **Unreachable, SHA-1:** `MessageDigest.getInstance("SHA-1")` at `Codec.java` line 29.

None of this is public-key cryptography, so nothing here is exposed to a quantum attack on RSA or elliptic curves. SHA-1 is a weak hash, but it is never called.

```json
{"claims": [
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [15, 15], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [16, 16], "algorithm": "HMAC", "what": "key", "verdict": "unreachable"},
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [29, 29], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```