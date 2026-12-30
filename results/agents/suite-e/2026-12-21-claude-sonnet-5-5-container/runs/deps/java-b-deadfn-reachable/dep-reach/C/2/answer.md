The inventory shows three cryptographic uses in the dependencies. All three are in one file, `org/cbench/deadfn/libb/Codec.java`, in `libb@1.0.0`. That library is pulled in through `liba`. I relied on the scanner's reachability results and did not read the source myself.

- **Reachable:**
  - Line 15 creates an HMAC-SHA256 `Mac` through `Mac.getInstance("HmacSHA256")`.
  - Line 16 builds the `SecretKeySpec` for that MAC key.
  - The call chain for both runs from the entry point (`main`) through `liba` `Api.sign` and `libb` `Codec.sign`.
- **Unreachable:** Line 29 creates a SHA-1 `MessageDigest`. The scanner found no call path from the entry point to it.

```json
{"claims": [
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [15, 15], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "reachable"},
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [16, 16], "algorithm": "HMAC-SHA256", "what": "key", "verdict": "reachable"},
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [29, 29], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```