Main.main only prints "hello". `run` is never called from `main`, so the dependency chain Sealer.seal → Relay.seal → Codec.mac is never reached from the entry point.

The only cryptographic use in the dependencies is in `libc` (`org.cbench.depth3:libc`), in `Codec.mac`. It computes HMAC-SHA256 with a hardcoded key (lines 56–58). Because nothing calls it from `main`, it is unreachable. `liba` and `libb` only pass the call along and perform no cryptography themselves.

```json
{"claims": [{"component": "org.cbench.depth3:libc", "file": "src/main/java/org/cbench/depth3/libc/Codec.java", "lines": [56, 58], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```