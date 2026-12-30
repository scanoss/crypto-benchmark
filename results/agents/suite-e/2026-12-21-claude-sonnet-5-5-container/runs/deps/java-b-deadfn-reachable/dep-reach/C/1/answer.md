The inventory lists three cryptographic uses in dependencies. All three are in `org/cbench/deadfn/libb/Codec.java`, in the component `pkg:maven/org.cbench.deadfn/libb@1.0.0`. I took reachability from the inventory's call-chain data and did not read the source myself.

**Reachable.** The call chain runs `liba.Api.sign`, then `libb.Codec.sign`, and ends at the crypto call. The inventory marks the entry kind as `main`.
- Line 15: `Mac.getInstance("HmacSHA256")` creates an HMAC-SHA256 MAC.
- Line 16: `new SecretKeySpec(KEY, "HmacSHA256")` creates the HMAC secret key.

**Unreachable.** The inventory shows no call path from the entry point.
- Line 29: `MessageDigest.getInstance("SHA-1")` creates a SHA-1 hash. Nothing in the application calls it.

None of these uses is quantum-vulnerable public-key cryptography. The inventory marks all three "not applicable" for post-quantum status.

```json
{"claims": [
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [15, 15], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "reachable"},
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [16, 16], "algorithm": "HMAC-SHA256", "what": "key", "verdict": "reachable"},
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [29, 29], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```