The inventory lists three cryptographic uses in dependencies. All three are in `org/cbench/deadfn/libb/Codec.java`, in `org.cbench.deadfn/libb@1.0.0`. That is a transitive dependency, reached through `liba`. I took the reachability verdicts from the scanner's call chains. I didn't open the source to check them.

**Reachable** (the call chain is `liba.Api.sign` → `libb.Codec.sign`):
- Line 15: `Mac.getInstance("HmacSHA256")` computes an HMAC-SHA256.
- Line 16: `new SecretKeySpec(KEY, "HmacSHA256")` builds the HMAC secret key.

**Unreachable:**
- Line 29: `MessageDigest.getInstance("SHA-1")` is a SHA-1 hash. The scanner found no call path to it from the entry point.

None of these is a public-key algorithm, so none is a quantum-vulnerable primitive such as RSA or ECDSA. SHA-1 is weak, but it is never called. HMAC-SHA256 is not affected by quantum attacks in a way that forces migration.

```json
{"claims": [
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [15, 15], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "reachable"},
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [16, 16], "algorithm": "HMAC-SHA256", "what": "key", "verdict": "reachable"},
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [29, 29], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```