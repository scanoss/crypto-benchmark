The application has one cryptographic use in its dependencies, and the entry point reaches it.

The call path is `Main.main` → `Main.run` → `Sealer.seal` (liba) → `Relay.seal` (libb) → `Codec.mac` (libc). `Codec.mac` computes an HMAC-SHA256 with a hardcoded key, at `Codec.java` lines 14–16. The three libraries hold no other cryptographic calls, so nothing is unreachable. I read the sources only and did not run the application.

```json
{"claims": [{"component": "org.cbench.depth3:libc", "file": "src/main/java/org/cbench/depth3/libc/Codec.java", "lines": [14, 16], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```