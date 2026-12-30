The application reaches one cryptographic use in its dependencies, and no dependency code calls any other cryptography.

The call chain is `Main.main` → `Main.run` → `Sealer.seal` (liba) → `Relay.seal` (libb) → `Codec.mac` (libc). `Codec.mac` computes an HMAC-SHA256. It calls `Mac.getInstance("HmacSHA256")` on line 56, `mac.init(new SecretKeySpec(KEY, ...))` on line 57 and `mac.doFinal(data)` on line 58. I count that as one use and report it at lines 56–58.

`Sealer` and `Relay` only pass data along, so they contain no cryptography. I read the source of all three libraries and found nothing else in them. I did not decompile the jars, and I assumed the source matches them.

Because HMAC-SHA256 is a symmetric MAC, it is not a quantum-vulnerable public-key use.

```json
{"claims": [{"component": "org.cbench.depth3:libc:1.0.0", "file": "src/main/java/org/cbench/depth3/libc/Codec.java", "lines": [56, 58], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```