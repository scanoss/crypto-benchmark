The application's `main` only prints "hello". It never calls `run`, and nothing else calls `run` either. So the one cryptographic use in the dependencies is not reachable from the entry point.

The call chain is `Main.run` → `Sealer.seal` (liba) → `Relay.seal` (libb) → `Codec.mac` (libc). It starts at `run`, which is dead code, not at `main`. The use is HMAC-SHA256, computed at `Codec.java` lines 56–58 with `Mac.getInstance("HmacSHA256")`, `mac.init` and `mac.doFinal`. I report it as one claim spanning those lines. I read the sources and did not decompile the jars or build a call graph.

```json
{"claims": [{"component": "pkg:maven/org.cbench.depth3/libc@1.0.0", "file": "src/main/java/org/cbench/depth3/libc/Codec.java", "lines": [56, 58], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```