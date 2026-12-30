The inventory lists three cryptographic uses in the dependencies. All three are in `org/cbench/deadfn/libb/Codec.java`, in `libb`, which is a transitive dependency reached through `liba`. I took the reachability verdicts from the scanner's call chains and didn't check them in the source.

- **Reachable, line 15:** `Mac.getInstance("HmacSHA256")` creates an HMAC-SHA256 MAC. The call path is `liba.Api.sign` → `libb.Codec.sign` → `Mac.getInstance`.
- **Reachable, line 16:** `new SecretKeySpec(KEY, "HmacSHA256")` builds the HMAC key. It's on the same `Api.sign` → `Codec.sign` path.
- **Unreachable, line 29:** `MessageDigest.getInstance("SHA-1")` is a SHA-1 hash. The scanner found no call path to it from the entry point.

```json
{"claims": [
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [15, 15], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [16, 16], "algorithm": "HMAC", "what": "key", "verdict": "reachable"},
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [29, 29], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```