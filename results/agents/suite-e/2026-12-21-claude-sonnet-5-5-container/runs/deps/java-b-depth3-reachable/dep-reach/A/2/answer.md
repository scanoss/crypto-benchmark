Codec.java has one cryptographic use, and the application's entry point reaches it.

The call path is `Main.main` → `Main.run` → `Sealer.seal` (liba) → `Relay.seal` (libb) → `Codec.mac` (libc). In `Codec.mac`, line 56 creates an HMAC-SHA256 `Mac` object. Line 57 loads a hardcoded key into it. Line 58 computes the MAC. I report the whole operation as one claim on lines 56–58.

I found no cryptography in liba or libb, so I have nothing to report as unreachable. The dependencies are only those three libraries, and I read all of their source.

```json
{"claims": [{"component": "org.cbench.depth3:libc:1.0.0", "file": "src/main/java/org/cbench/depth3/libc/Codec.java", "lines": [56, 58], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```