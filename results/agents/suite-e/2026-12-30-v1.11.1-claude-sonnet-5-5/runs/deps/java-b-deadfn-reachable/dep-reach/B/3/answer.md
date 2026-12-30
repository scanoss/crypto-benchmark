I found three cryptographic uses in the dependencies. The application's call paths reach two of them, and one is never called.

**Reachable.** `liba`'s `Api.sign` calls `Codec.sign` in `libb`, and `Codec.sign` makes both calls below:
- `Codec.java` line 15 creates an HMAC-SHA256 MAC with `Mac.getInstance("HmacSHA256")`.
- `Codec.java` line 16 builds the secret key for that MAC with `SecretKeySpec`.

**Unreachable.** No call path from the entry point reaches `Codec.java` line 29. That line computes a SHA-1 digest with `MessageDigest.getInstance("SHA-1")`.

The two reachable uses are HMAC-SHA256, which this inventory marks as not applicable to post-quantum risk. The SHA-1 digest is in dead code, so it doesn't affect a migration unless something starts calling it.

```json
{"claims": [
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [15, 15], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "reachable"},
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [16, 16], "algorithm": "HMAC-SHA256", "what": "key", "verdict": "reachable"},
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [29, 29], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```