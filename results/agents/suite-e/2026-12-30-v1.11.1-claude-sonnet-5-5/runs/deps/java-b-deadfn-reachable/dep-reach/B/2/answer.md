I found three cryptographic uses in the dependencies, all in `org.cbench.deadfn:libb@1.0.0`. `libb` is pulled in through `liba`. The application reaches two of them from its entry point, and the third is never called.

**Reachable.** The call path is `liba.Api.sign`, then `libb.Codec.sign`.
- `Codec.java` line 15 creates an HMAC-SHA256 MAC with `Mac.getInstance("HmacSHA256")`.
- `Codec.java` line 16 builds the HMAC secret key with `SecretKeySpec`.

**Unreachable.** The scanner found no call path to it.
- `Codec.java` line 29 computes a SHA-1 digest with `MessageDigest.getInstance("SHA-1")`.

None of the three uses is post-quantum-vulnerable public-key cryptography. HMAC-SHA256 and SHA-1 are symmetric or hash primitives, and the scanner marks them "not applicable" for post-quantum status.

```json
{"claims": [
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [15, 15], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "reachable"},
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [16, 16], "algorithm": "HMAC-SHA256", "what": "key", "verdict": "reachable"},
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [29, 29], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```