The inventory shows three cryptographic uses in the dependencies. All three are in `libb` (`org.cbench.deadfn:libb@1.0.0`), in `Codec.java`, and the scanner marks all three unreachable. `libb` is pulled in through `liba`. I did not open the source or trace the call graph myself, so the verdicts rest on the scanner's reachability analysis.

- **HMAC-SHA256, line 15:** `Mac.getInstance("HmacSHA256")` creates the MAC. It is unreachable.
- **HMAC key, line 16:** `new SecretKeySpec(KEY, "HmacSHA256")` builds the MAC's secret key. It is unreachable.
- **SHA-1, line 29:** `MessageDigest.getInstance("SHA-1")` creates a digest. It is unreachable.

No dependency cryptography is reachable from the application's entry point. HMAC-SHA256 and SHA-1 are not public-key algorithms, so a post-quantum migration would not need to replace them.

```json
{"claims": [
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [15, 15], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [16, 16], "algorithm": "HMAC-SHA256", "what": "key", "verdict": "unreachable"},
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [29, 29], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```