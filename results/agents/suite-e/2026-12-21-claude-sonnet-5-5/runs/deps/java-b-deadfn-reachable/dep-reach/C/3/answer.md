Of the three cryptographic uses the inventory found in dependencies, two are reachable from the application's entry point and one is not. I took reachability from the inventory's call chains and did not read the source files myself.

**Reachable.** The call path is `Api.sign` in `liba`, then `Codec.sign` in `libb`, then the crypto call.
- `libb` `Codec.java` line 15 creates an HMAC-SHA256 MAC with `Mac.getInstance("HmacSHA256")`.
- `libb` `Codec.java` line 16 builds the HMAC key with `new SecretKeySpec(KEY, "HmacSHA256")`.

**Unreachable.** `libb` `Codec.java` line 29 hashes with SHA-1 through `MessageDigest.getInstance("SHA-1")`. The inventory found no call path from the entry point to it.

All three uses are in `libb`, which the application reaches through `liba`. HMAC-SHA256 and SHA-1 are symmetric and hash primitives, so none of the three is a public-key algorithm that a quantum computer would break.

```json
{"claims": [
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [15, 15], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "reachable"},
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [16, 16], "algorithm": "HMAC-SHA256", "what": "key", "verdict": "reachable"},
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [29, 29], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```