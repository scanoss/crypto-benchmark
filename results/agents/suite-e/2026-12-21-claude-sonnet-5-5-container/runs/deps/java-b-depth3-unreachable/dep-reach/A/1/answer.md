The application's entry point never reaches any cryptography in its dependencies.

`Main.main` only prints "hello". `Main.run` calls `Sealer.seal`, but nothing calls `run`. The chain `Sealer.seal` → `Relay.seal` → `Codec.mac` is therefore dead code from the entry point.

The only cryptographic use in any dependency is in `libc` (`org.cbench.depth3:libc`). `Codec.mac`, at lines 56–58 of its source file, computes an HMAC-SHA256 with a hard-coded key. I marked it unreachable. `liba` and `libb` contain no cryptography of their own. I read the source files only, so I did not run the application or check for reflection.

```json
{"claims": [{"component": "org.cbench.depth3:libc", "file": "src/main/java/org/cbench/depth3/libc/Codec.java", "lines": [56, 58], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```