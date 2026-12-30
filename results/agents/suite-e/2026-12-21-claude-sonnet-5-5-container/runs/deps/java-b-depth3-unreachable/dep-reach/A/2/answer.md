Nothing in the dependencies' cryptography is reachable from the entry point. The only cryptographic use is in `libc`, and no call path from `main` leads to it.

- **Entry point:** `Main.main` only prints "hello" (`run.txt` shows the same output).
- **Dead code:** `Main.run` calls `Sealer.seal`, which calls `Relay.seal`, which calls `Codec.mac`. Nothing calls `Main.run`, so that chain never runs.
- **The use:** `Codec.mac` in `libc` (`org/cbench/depth3/libc/Codec.java`, lines 13–15) computes an HMAC-SHA256 with a hard-coded key. It does this through `Mac.getInstance("HmacSHA256")`, `mac.init(...)` and `mac.doFinal(...)`. I report it as one claim, marked unreachable.
- **Other dependencies:** `liba` and `libb` contain no cryptographic calls of their own. They only pass the call along.
- **Limits of the check:** I read the source and did not run the application. The classpath holds only these three libraries.

```json
{"claims": [{"component": "org.cbench.depth3:libc:1.0.0", "file": "src/main/java/org/cbench/depth3/libc/Codec.java", "lines": [13, 15], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```