The inventory lists three cryptographic uses in the dependencies. All three are in `libb`, which the application reaches through `liba`. Two are reachable from the entry point and one is not.

**Reachable**
- `org/cbench/deadfn/libb/Codec.java`, line 15: HMAC-SHA256, via `Mac.getInstance("HmacSHA256")`. The call chain is `liba.Api.sign`, then `libb.Codec.sign`.
- `org/cbench/deadfn/libb/Codec.java`, line 16: the `SecretKeySpec` for the HMAC key, created in the same `sign` call chain.

**Unreachable**
- `org/cbench/deadfn/libb/Codec.java`, line 29: SHA-1, via `MessageDigest.getInstance("SHA-1")`. The inventory shows no call path from the entry point to it.

None of the three uses involves public-key cryptography. HMAC-SHA256 and the SHA-1 digest are symmetric or hash primitives, and the inventory marks all three as not applicable for post-quantum status.

```json
{"claims": [
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [15, 15], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "reachable"},
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [16, 16], "algorithm": "HMAC-SHA256", "what": "key", "verdict": "reachable"},
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [29, 29], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```