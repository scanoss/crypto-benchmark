The application never reaches any cryptography in its dependencies. The only cryptographic use is an HMAC-SHA256 in `libc`, and no call path from the entry point runs it.

- **Entry point:** `Main.main` only prints "hello". `run.txt` confirms this, since it holds just `hello`.
- **Dead end in the app:** `Main.run` calls `Sealer.seal`, but nothing calls `run`.
- **Call chain below it:** `Sealer.seal` calls `Relay.seal`. `Relay.seal` calls `Codec.mac`.
- **The use:** `Codec.mac` in `libc` calls `Mac.getInstance("HmacSHA256")`, `init` with a hard-coded key, and `doFinal`. I report it as one HMAC use at lines 14–16 of `Codec.java`.
- **Other dependencies:** `liba` and `libb` contain no cryptographic calls of their own.

I read the source of the app and the three libraries. I didn't decompile the jars, so I'm assuming they match the source.

```json
{"claims": [{"component": "org.cbench.depth3:libc:1.0.0", "file": "src/main/java/org/cbench/depth3/libc/Codec.java", "lines": [14, 16], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```