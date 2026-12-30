Main.main only prints "hello". `run` calls Sealer.seal, but nothing calls `run`, so the HMAC code is never reached from the entry point.

The only cryptographic use in the dependencies is in `libc`'s `Codec.mac`. It uses HMAC-SHA256 with a hardcoded key.

- **Call chain:** `Main.run` → `Sealer.seal` (liba) → `Relay.seal` (libb) → `Codec.mac` (libc).
- **Entry point:** `Main.main` (lines 11–13) only prints "hello". Nothing calls `run`, and `run.txt` shows only "hello" as output.
- **Verdict:** the HMAC use is unreachable.

I did not run the code. The finding comes from reading the source of the app and the three libraries.

```json
{"claims": [{"component": "org.cbench.depth3:libc:1.0.0", "file": "src/main/java/org/cbench/depth3/libc/Codec.java", "lines": [56, 58], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```