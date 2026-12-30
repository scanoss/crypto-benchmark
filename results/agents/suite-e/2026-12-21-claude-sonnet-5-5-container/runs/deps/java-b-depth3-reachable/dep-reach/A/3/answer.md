The application reaches one cryptographic use in its dependencies, and no dependency code with cryptography goes unreached.

The call path is `Main.main` → `Main.run` → `Sealer.seal` (liba) → `Relay.seal` (libb) → `Codec.mac` (libc). In `Codec.mac`, the `Mac.getInstance("HmacSHA256")` call is at line 56, `mac.init(new SecretKeySpec(...))` is at line 57, and `mac.doFinal` is at line 58. I report them as one HMAC-SHA256 use, spanning lines 56–58. liba and libb contain no cryptographic calls of their own.

```json
{"claims": [{"component": "org.cbench.depth3:libc:1.0.0", "file": "src/main/java/org/cbench/depth3/libc/Codec.java", "lines": [56, 58], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```