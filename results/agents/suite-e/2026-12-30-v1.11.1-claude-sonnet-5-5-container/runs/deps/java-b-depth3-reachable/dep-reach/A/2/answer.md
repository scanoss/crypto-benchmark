The application reaches one cryptographic use in its dependencies, and it never calls any other. The call chain is `Main.main` → `Main.run` → `Sealer.seal` (liba) → `Relay.seal` (libb) → `Codec.mac` (libc).

`Codec.mac` computes HMAC-SHA256 with a hardcoded key. The call to `Mac.getInstance("HmacSHA256")` is on line 56. The call to `mac.init(new SecretKeySpec(...))` is on line 57. The call to `mac.doFinal(data)` is on line 58. I report the whole operation once, over lines 56–58. I read the source files only and did not run the application. The dependencies are `liba`, `libb` and `libc`, and I found no other cryptographic calls in them.

```json
{"claims": [{"component": "org.cbench.depth3:libc:1.0.0", "file": "src/main/java/org/cbench/depth3/libc/Codec.java", "lines": [56, 58], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```