main only prints "hello". `run` is never called, so the chain from `main` to `Codec.mac` is not reachable.

The only cryptography in the dependencies is one HMAC-SHA256 use in `libc` (`Codec.mac`). The call chain is `Main.run`, then `Sealer.seal` in `liba`, then `Relay.seal` in `libb`, then `Codec.mac` in `libc`. Nothing calls `Main.run` from the entry point, so I marked it unreachable.

I read the Java sources of the app and its three libraries. I did not decompile the jars or look for reflection or other indirect calls. I found no other dependencies.

The call is one use. It spans lines 56–58 (`Mac.getInstance`, `mac.init`, `mac.doFinal`). I claimed it once, on lines 56–58.

```json
{"claims": [{"component": "org.cbench.depth3:libc", "file": "src/main/java/org/cbench/depth3/libc/Codec.java", "lines": [56, 58], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```