Three cryptographic uses appear in the dependencies, all in `libb`'s `Codec.java`. I relied on the scanner's reachability results and did not open the source myself.

- **Reachable:** `Codec.java` line 15 creates an HMAC-SHA256 `Mac`, and line 16 builds the `SecretKeySpec` for it. Both are called through `Api.sign` in `liba`, which calls `Codec.sign` in `libb`, and the scanner traced that path from the application's `main`.
- **Unreachable:** `Codec.java` line 29 computes a SHA-1 `MessageDigest`. The scanner found no call path from the entry point to it.

```json
{"claims": [
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [15, 15], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "reachable"},
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [16, 16], "algorithm": "HMAC-SHA256", "what": "key", "verdict": "reachable"},
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [29, 29], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```