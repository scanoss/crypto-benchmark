main() only prints "hello". `run()` is never called from `main`, so it is dead code and the chain below it is never reached from the entry point.

The only cryptography in the dependencies is one HMAC-SHA256 in `libc`, at `Codec.java` lines 56–58. It is reached only through `Main.run` → `Sealer.seal` → `Relay.seal` → `Codec.mac`. Nothing calls `Main.run`, so no call path from `main` reaches it, and I mark it unreachable. I read the source of all three libraries and the app; I did not look for reflective calls.

`Mac.getInstance`, `init` and `doFinal` are one MAC operation, so I report them as one claim over lines 56–58.

```json
{"claims": [{"component": "org.cbench.depth3:libc", "file": "src/main/java/org/cbench/depth3/libc/Codec.java", "lines": [56, 58], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```