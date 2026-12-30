Three uses turned up in the dependencies. All three are in one file, `Codec.java` in `org.cbench.deadfn:libb@1.0.0`, which is pulled in through `liba`. I did not open the source. The verdicts rest on the scanner's reachability results.

**Reachable.** The call chain `liba.Api.sign` → `libb.Codec.sign` runs both of these:
- **HMAC-SHA256**, line 15: `Mac.getInstance("HmacSHA256")`.
- **Secret key**, line 16: `new SecretKeySpec(KEY, "HmacSHA256")`, the key used to initialise that MAC.

**Unreachable.**
- **SHA-1**, line 29: `MessageDigest.getInstance("SHA-1")`. The scanner found no call path from the entry point to it.

```json
{"claims": [
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [15, 15], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "reachable"},
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [16, 16], "algorithm": "HMAC-SHA256", "what": "key", "verdict": "reachable"},
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [29, 29], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```