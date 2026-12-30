The inventory has three findings. All three are in one file, `org/cbench/deadfn/libb/Codec.java`, in the dependency `libb@1.0.0`. The application pulls in `libb` through `liba`. The scanner marks all three as unreachable, so no call path from the entry point runs them. I didn't check this beyond the scanner's reachability field.

**Unreachable (the application never calls these):**
- Lines 15–16: `Mac.getInstance("HmacSHA256")` creates an HMAC-SHA256 MAC. Line 16 keys it with `SecretKeySpec`. I reported the keying as its own claim, with the algorithm given as HMAC-SHA256.
- Line 29: `MessageDigest.getInstance("SHA-1")` creates a SHA-1 hash.

**Reachable:** none. The inventory shows no cryptographic use in a dependency that the application runs.

None of these uses is quantum-vulnerable public-key cryptography. The scanner marks all three as not applicable for post-quantum status.

```json
{"claims": [
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [15, 15], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [16, 16], "algorithm": "HMAC-SHA256", "what": "key", "verdict": "unreachable"},
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [29, 29], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```