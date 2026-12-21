The inventory lists three cryptographic uses in the application's dependencies. Two are reachable from the entry point and one is not. All three are in `libb`, which the application reaches through `liba`.

- **Reachable:** `Codec.java` line 15 creates an HMAC-SHA256 instance with `Mac.getInstance`. The call path is `liba.Api.sign`, then `libb.Codec.sign`, then `Mac.getInstance`. The scanner reports the entry point as `main`.
- **Reachable:** `Codec.java` line 16 builds the HMAC secret key with `SecretKeySpec`. It is on the same call path as line 15.
- **Unreachable:** `Codec.java` line 29 computes a SHA-1 digest with `MessageDigest.getInstance`. The scanner found no call path from the entry point to it.

```json
{"claims": [
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [15, 15], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "reachable"},
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [16, 16], "algorithm": "HMAC-SHA256", "what": "key", "verdict": "reachable"},
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [29, 29], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```