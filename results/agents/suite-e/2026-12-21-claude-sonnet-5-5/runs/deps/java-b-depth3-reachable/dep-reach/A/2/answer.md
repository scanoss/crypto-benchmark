The application reaches one cryptographic use in its dependencies, and it never leaves one uncalled. I read the sources in the project directory, and I did not run the application.

The call path is `Main.main` → `Main.run` → `Sealer.seal` (liba) → `Relay.seal` (libb) → `Codec.mac` (libc).

`Codec.mac` computes an HMAC-SHA256 with a hardcoded key. The call spans lines 56–58 of `Codec.java`: `Mac.getInstance("HmacSHA256")`, `mac.init(new SecretKeySpec(...))` and `mac.doFinal(data)`. I reported it as one claim, "reachable".

The `Sealer.java` and `Relay.java` files only pass data along and make no cryptographic calls of their own. I found no other cryptographic use in the dependencies.

```json
{"claims": [{"component": "org.cbench.depth3:libc:1.0.0", "file": "src/main/java/org/cbench/depth3/libc/Codec.java", "lines": [56, 58], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```