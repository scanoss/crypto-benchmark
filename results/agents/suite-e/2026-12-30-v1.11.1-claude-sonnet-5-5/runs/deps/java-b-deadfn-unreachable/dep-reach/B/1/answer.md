The inventory has three findings. All three are in one file, `org/cbench/deadfn/libb/Codec.java`, in `libb@1.0.0`. `libb` is a transitive dependency, pulled in through `liba@1.0.0`. The scanner marks every finding unreachable, so no call path from the application's entry point reaches any of them. I took that reachability flag from the scanner and did not trace the call paths myself.

- **Lines 15–16:** `Mac.getInstance("HmacSHA256")` creates the HMAC-SHA256 object. `mac.init(new SecretKeySpec(KEY, "HmacSHA256"))` sets up its secret key. This is one MAC use, so I report it as a single claim over lines 15–16.
- **Line 29:** `MessageDigest.getInstance("SHA-1")` creates a SHA-1 hash. SHA-1 is weak against collisions, but that is a separate matter from the quantum question.

None of the three is reachable. HMAC-SHA256 and SHA-1 are not public-key algorithms, so a quantum computer does not break them in the way it breaks RSA or ECDSA. The scanner lists all three as not applicable for post-quantum status. The application reaches no dependency cryptography that would need migrating.

```json
{"claims": [
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [15, 16], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [29, 29], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```