The inventory lists three uses of cryptography in the dependencies. All three are in `Codec.java` in `libb`, a transitive dependency reached through `liba`. I didn't open the source files myself, so the verdicts come from the scanner's reachability data.

**Reachable.** The call chain is `liba.Api.sign` → `libb.Codec.sign`.
- `Codec.java` line 15 creates an HMAC-SHA256 MAC with `Mac.getInstance("HmacSHA256")`.
- `Codec.java` line 16 builds the HMAC secret key with `new SecretKeySpec(KEY, "HmacSHA256")`.

**Unreachable.** The scanner found no call path from the entry point.
- `Codec.java` line 29 computes a SHA-1 digest with `MessageDigest.getInstance("SHA-1")`.

None of the three is a post-quantum concern. The scanner marks all of them "not applicable". HMAC-SHA256 and SHA-1 are symmetric or hash primitives, not public-key algorithms.

```json
{"claims": [
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [15, 15], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "reachable"},
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [16, 16], "algorithm": "HMAC-SHA256", "what": "key", "verdict": "reachable"},
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [29, 29], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```