The inventory lists two cryptographic uses in the dependencies. Both are in `libc` 1.0.0, in `org/cbench/depth3/libc/Codec.java`, and both are reachable. I did not open the source. The verdicts rely on the scanner's call chains, not on my own reading of the code.

The call path to both runs through the dependency chain `liba` → `libb` → `libc`. The call chain is `Sealer.seal` → `Relay.seal` → `Codec.mac`.

- **Line 14:** `Mac.getInstance("HmacSHA256")` creates an HMAC-SHA256 MAC. It is reachable.
- **Line 15:** `new SecretKeySpec(KEY, "HmacSHA256")` creates the secret key for that MAC. It is reachable. I recorded it as a key with the algorithm HMAC.

The inventory has no unreachable findings, so I have no cryptographic use to report as never called. HMAC-SHA256 is a symmetric MAC, and the scanner marks it as not applicable to the post-quantum question.

```json
{"claims": [
{"component": "pkg:maven/org.cbench.depth3/libc@1.0.0", "file": "org/cbench/depth3/libc/Codec.java", "lines": [14, 14], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "reachable"},
{"component": "pkg:maven/org.cbench.depth3/libc@1.0.0", "file": "org/cbench/depth3/libc/Codec.java", "lines": [15, 15], "algorithm": "HMAC", "what": "key", "verdict": "reachable"}
]}
```