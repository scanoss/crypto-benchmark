The application's entry point never reaches any cryptography in its dependencies. The only cryptographic use I found is in `libc`, and no call path from `main` runs it.

- **Entry point:** `Main.main` only prints "hello".
- **Dead code:** `Main.run` calls `Sealer.seal`, but nothing calls `run`.
- **Dependency chain:** `Sealer.seal` calls `Relay.seal`, which calls `Codec.mac`. `Codec.mac` is the only place that does cryptography.
- **The use itself:** `Codec.mac` creates an `HmacSHA256` MAC, initializes it with a hardcoded key and computes it (lines 14–16 of `Codec.java`).
- **Verdict:** `Codec.mac` is unreachable, because `main` never reaches `run`.

The claim's file path is relative to the `libc` dependency root. I read the source files only and ran no code.

```json
{"claims": [{"component": "org.cbench.depth3:libc", "file": "src/main/java/org/cbench/depth3/libc/Codec.java", "lines": [14, 16], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```