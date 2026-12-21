main only prints "hello". `Main.run` is the only caller of `Sealer.seal`, and nothing calls `run`. So the HMAC in libc is not reachable from the entry point.

The call chain is `Main.run` → `Sealer.seal` → `Relay.seal` → `Codec.mac`. It starts at `run`, not at `main`.

The only cryptographic use in the dependencies is in `org.cbench.depth3:libc` (`Codec.java`). It is an HMAC-SHA256 computed with a hardcoded key. I report it as one claim, spanning lines 56–58: `Mac.getInstance`, `mac.init` and `mac.doFinal`. The application and the other two dependencies (liba and libb) contain no cryptographic calls of their own.

```json
{"claims": [{"component": "org.cbench.depth3:libc", "file": "src/main/java/org/cbench/depth3/libc/Codec.java", "lines": [56, 58], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```