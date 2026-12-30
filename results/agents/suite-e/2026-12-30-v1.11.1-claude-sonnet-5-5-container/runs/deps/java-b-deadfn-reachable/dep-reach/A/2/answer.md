Only one cryptographic use in the dependencies is reachable from the entry point. A second one is never called.

The call path is `Main.main`, then `Api.sign` in liba, then `Codec.sign` in libb. `Codec.sign` computes an HMAC-SHA256 with a hardcoded key, so it is reachable. I read the sources only and did not run the application.

`Codec.legacyDigest` computes SHA-1. Nothing calls it, so it is unreachable. `Api.checksum` and `Codec.checksum` are a plain XOR loop, not cryptography.

```json
{"claims": [
{"component": "org.cbench.deadfn:libb", "file": "src/main/java/org/cbench/deadfn/libb/Codec.java", "lines": [15, 17], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "org.cbench.deadfn:libb", "file": "src/main/java/org/cbench/deadfn/libb/Codec.java", "lines": [29, 30], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```