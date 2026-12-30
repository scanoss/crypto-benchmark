The application never reaches any of the cryptography in its dependencies. The dependencies contain one cryptographic use, an HMAC-SHA256 computation, and it is unreachable.

The use is in `libc` (`org.cbench.depth3:libc@1.0.0`), in `Codec.mac`. It is reached only through the chain `liba` → `libb` → `libc`. The scanner reports two findings in `Codec.java`. Both belong to this one HMAC operation:
- **Line 14:** `Mac.getInstance("HmacSHA256")`.
- **Line 15:** `mac.init(new SecretKeySpec(KEY, "HmacSHA256"))`. This builds the HMAC key from a hardcoded secret, so I counted it as a key claim.

I read the source to check the scanner's "unreachable" result.
- `Main.main` only prints "hello".
- The one method that would reach the HMAC is `Main.run`, which calls `Sealer.seal`, then `Relay.seal`, then `Codec.mac`. Nothing calls `run`, and it is not the entry point, so no call path from `main` gets there.

HMAC-SHA256 is a symmetric primitive, so it is not a post-quantum migration concern in any case.

```json
{"claims": [
{"component": "pkg:maven/org.cbench.depth3/libc@1.0.0", "file": "org/cbench/depth3/libc/Codec.java", "lines": [14, 14], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:maven/org.cbench.depth3/libc@1.0.0", "file": "org/cbench/depth3/libc/Codec.java", "lines": [15, 15], "algorithm": "HMAC-SHA256", "what": "key", "verdict": "unreachable"}
]}
```