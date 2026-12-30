The inventory lists two cryptographic uses in the dependencies. Both are in `libc` and both are reachable. I took the reachability verdicts from the inventory's call chains and didn't open the source files to check them.

Both uses sit in `org/cbench/depth3/libc/Codec.java`, in the `Codec.mac` method. The inventory gives this call path from the entry point:
`Main.run` → `liba.Sealer.seal` → `libb.Relay.seal` → `libc.Codec.mac`

- **Line 14:** `Mac.getInstance("HmacSHA256")` creates an HMAC-SHA256 MAC. It is reachable.
- **Line 15:** `new SecretKeySpec(KEY, "HmacSHA256")` builds the HMAC secret key. It is reachable.

The inventory found no unreachable cryptography in any dependency. Nothing in it is quantum-vulnerable public-key cryptography. HMAC-SHA256 is a symmetric primitive, and the scanner marks both findings "not_applicable" for post-quantum status.

```json
{"claims": [
{"component": "pkg:maven/org.cbench.depth3/libc@1.0.0", "file": "org/cbench/depth3/libc/Codec.java", "lines": [14, 14], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "reachable"},
{"component": "pkg:maven/org.cbench.depth3/libc@1.0.0", "file": "org/cbench/depth3/libc/Codec.java", "lines": [15, 15], "algorithm": "HMAC-SHA256", "what": "key", "verdict": "reachable"}
]}
```