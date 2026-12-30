The application reaches one cryptographic use in its dependencies, and it never calls any other.

The call chain is `Main.main` → `Main.run` → `Sealer.seal` (liba) → `Relay.seal` (libb) → `Codec.mac` (libc). In `Codec.mac`, `Mac.getInstance("HmacSHA256")` and `mac.init` at lines 14–15 set up an HMAC-SHA256 with a hardcoded key. `mac.doFinal` on line 16 computes the tag. I report the three lines as one use, lines 14–16.

The only other dependency code, `Sealer` and `Relay`, contains no cryptographic calls. I found no unreachable cryptographic uses. I read the source files of the three libraries and the application's `Main.java`. I didn't inspect the compiled jars.

```json
{"claims": [{"component": "org.cbench.depth3:libc", "file": "src/main/java/org/cbench/depth3/libc/Codec.java", "lines": [14, 16], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```