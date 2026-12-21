I found three cryptographic uses in the dependencies. All three are in `libb`, which the application gets through `liba`. The scanner's call chains show two are reachable from the application's entry point (`main`) and one is not.

**Reachable.** The chain is `liba.Api.sign` → `libb.Codec.sign`.
- `Codec.java` line 15 creates an HMAC-SHA256 instance with `Mac.getInstance("HmacSHA256")`.
- `Codec.java` line 16 builds the HMAC key with `new SecretKeySpec(KEY, "HmacSHA256")`.

**Unreachable.** The scanner found no call path from the entry point.
- `Codec.java` line 29 computes a SHA-1 digest with `MessageDigest.getInstance("SHA-1")`.

None of these three uses is public-key cryptography, so none is exposed to quantum attacks on RSA or elliptic curves. SHA-1 is a weak hash, but the application never calls it.

```json
{"claims": [
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [15, 15], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "reachable"},
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [16, 16], "algorithm": "HMAC-SHA256", "what": "key", "verdict": "reachable"},
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [29, 29], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```