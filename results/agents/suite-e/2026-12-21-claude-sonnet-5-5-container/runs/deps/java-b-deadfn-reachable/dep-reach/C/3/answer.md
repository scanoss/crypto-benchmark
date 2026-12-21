The scanner found three cryptographic uses in the dependencies. All three are in `org/cbench/deadfn/libb/Codec.java`, in `pkg:maven/org.cbench.deadfn/libb@1.0.0`. That library is a transitive dependency, reached through `liba`. I relied on the scanner's reachability results and did not open the source files myself.

**Reachable** (call chain `liba.Api.sign` → `libb.Codec.sign`, starting from `main`):
- **Line 15:** `Mac.getInstance("HmacSHA256")` computes an HMAC-SHA256 tag.
- **Line 16:** `new SecretKeySpec(KEY, "HmacSHA256")` builds the secret key for that HMAC.

**Unreachable:**
- **Line 29:** `MessageDigest.getInstance("SHA-1")` computes a SHA-1 hash. No call path from the entry point reaches it.

None of these three uses is quantum-vulnerable public-key cryptography. HMAC-SHA256 and SHA-1 are symmetric or hash primitives, so the scanner marks them "not applicable" for post-quantum status. SHA-1 is weak for other reasons, but it is dead code here.

```json
{"claims": [
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [15, 15], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "reachable"},
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [16, 16], "algorithm": "HMAC-SHA256", "what": "key", "verdict": "reachable"},
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [29, 29], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```