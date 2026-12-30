The application's entry point reaches one cryptographic use in its dependencies, and none are unreachable. The call chain is `Main.main` → `Main.run` → `Sealer.seal` (liba) → `Relay.seal` (libb) → `Codec.mac` (libc).

`Codec.mac` computes an HMAC-SHA256 over the input. It does this in two calls: `Mac.getInstance("HmacSHA256")` and `mac.init(new SecretKeySpec(...))`. The call that actually computes the MAC is `mac.doFinal(data)` on line 58. Line 57 builds a key object from a hardcoded key. I reported it as one claim covering lines 56–58, because it is a single MAC operation.

`Sealer` and `Relay` only pass the data along and contain no cryptography of their own. I read the source files of all three libraries and the application. I didn't decompile or inspect the jars, and I didn't run the application.

```json
{"claims": [{"component": "org.cbench.depth3:libc:1.0.0", "file": "src/main/java/org/cbench/depth3/libc/Codec.java", "lines": [56, 58], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```