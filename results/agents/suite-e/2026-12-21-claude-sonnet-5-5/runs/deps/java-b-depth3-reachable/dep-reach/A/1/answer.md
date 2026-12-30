The application reaches one cryptographic use in its dependencies, and it never calls any other.

The call path is `Main.main`, then `Main.run`, `Sealer.seal` (liba), `Relay.seal` (libb) and `Codec.mac` (libc). `Codec.mac` computes an HMAC-SHA256 with a hardcoded key. I found no other cryptographic use in liba, libb or libc, so there are no unreachable claims.

I read the source of the app and the three libraries. I did not compile or run anything.

The HMAC use is in `Codec.java` at lines 56–58 (`Mac.getInstance("HmacSHA256")` through `doFinal`). I reported it as one claim spanning those lines.

```json
{"claims": [{"component": "org.cbench.depth3:libc", "file": "src/main/java/org/cbench/depth3/libc/Codec.java", "lines": [56, 58], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```