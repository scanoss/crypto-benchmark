The application never reaches any dependency cryptography from its entry point, so the one use I found is unreachable.

- **Entry point:** `Main.main` only prints "hello". The helper `Main.run` calls `Sealer.seal`, but nothing calls `run`.
- **Chain into the dependencies:** `run` goes to `liba` `Sealer.seal`, then `libb` `Relay.seal`, then `libc` `Codec.mac`.
- **The use:** `Codec.mac` in `libc` computes an HMAC-SHA256 with a hardcoded key (`Mac.getInstance`, `init`, `doFinal`, lines 56–58). I report it as one claim.
- **Other uses:** `Sealer.java` and `Relay.java` make no cryptographic calls of their own.

The `libc` component name is taken from the `org.cbench.depth3.libc` package and the `libc-1.0.0` jar on the classpath.

```json
{"claims": [{"component": "org.cbench.depth3:libc@1.0.0", "file": "src/main/java/org/cbench/depth3/libc/Codec.java", "lines": [56, 58], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```