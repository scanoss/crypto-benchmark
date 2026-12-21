The inventory lists three cryptographic uses in dependencies. All three are in `libb`, a transitive dependency reached through `liba`. Two are reachable from the entry point and one is not.

**Reachable** (call chain `liba.Api.sign` → `libb.Codec.sign`, from `main`):
- `org/cbench/deadfn/libb/Codec.java`, line 15: `Mac.getInstance("HmacSHA256")`, an HMAC-SHA256 MAC.
- `org/cbench/deadfn/libb/Codec.java`, line 16: `new SecretKeySpec(KEY, "HmacSHA256")`, the HMAC secret key.

**Unreachable:**
- `org/cbench/deadfn/libb/Codec.java`, line 29: `MessageDigest.getInstance("SHA-1")`. The scanner found no call path from the entry point to it.

None of these three uses is quantum-vulnerable public-key cryptography. HMAC-SHA256 is a symmetric primitive, and SHA-1 is a hash that is weak for collision resistance but not a post-quantum concern.

```json
{"claims": [
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [15, 15], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "reachable"},
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [16, 16], "algorithm": "HMAC-SHA256", "what": "key", "verdict": "reachable"},
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [29, 29], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```