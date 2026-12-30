The application reaches one cryptographic use in its dependencies. It never calls any other.

The call path is `Main.main`, then `Main.run`, `Sealer.seal` (liba), `Relay.seal` (libb) and `Codec.mac` (libc). In `Codec.mac`, `Mac.getInstance("HmacSHA256")` is on line 56. `mac.init(...)` with a `SecretKeySpec` is on line 57. `mac.doFinal(data)` is on line 58. I report these as one HMAC-SHA256 use, on lines 56–58.

`liba` and `libb` only pass the call along and contain no cryptography of their own. I read the source files and did not run the application.

I found no unreachable cryptographic uses in the dependencies.

```json
{"claims": [{"component": "org.cbench.depth3:libc:1.0.0", "file": "src/main/java/org/cbench/depth3/libc/Codec.java", "lines": [56, 58], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```