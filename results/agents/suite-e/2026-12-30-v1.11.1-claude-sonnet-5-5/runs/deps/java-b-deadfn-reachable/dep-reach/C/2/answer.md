The inventory lists three cryptographic uses in the dependencies. All three are in `libb` (`org.cbench.deadfn/libb@1.0.0`), in `org/cbench/deadfn/libb/Codec.java`. I relied on the scanner's reachability results and did not read the source or check the call chains myself.

**Reachable** (call chain `liba.Api.sign` → `libb.Codec.sign`):
- Line 15: HMAC-SHA256 from `Mac.getInstance("HmacSHA256")`.
- Line 16: the HMAC secret key built with `SecretKeySpec`.

**Unreachable:**
- Line 29: SHA-1 from `MessageDigest.getInstance("SHA-1")`. The scanner found no call path to it from the entry point.

None of these three uses is public-key cryptography, so none is exposed to a quantum attack in the usual sense. The unreachable SHA-1 is dead code, so it needs no action.

```json
{"claims": [
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [15, 15], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "reachable"},
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [16, 16], "algorithm": "HMAC", "what": "key", "verdict": "reachable"},
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [29, 29], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```