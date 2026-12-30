Main calls only `Api.checksum`, which calls `Codec.checksum`. That method is an XOR loop and does no cryptography. Every crypto call in the dependencies sits in a method that Main never reaches.

The dependencies are `liba` (direct) and `libb` (transitive). I found three uses, all in `libb`'s `Codec.java`, and none is reachable from the entry point:

- **HMAC-SHA256, lines 45–47 (unreachable).** `Codec.sign` creates and initialises a `Mac` and computes the MAC. Its only caller is `Api.sign`, and nothing calls `Api.sign`.
- **SHA-1, lines 59–60 (unreachable).** `Codec.legacyDigest` hashes the data, and nothing calls it.
- **Not reported.** `Codec.checksum` (XOR) and `Api.checksum` perform no cryptographic operation.

```json
{"claims": [
{"component": "org.cbench.deadfn:libb", "file": "src/main/java/org/cbench/deadfn/libb/Codec.java", "lines": [45, 47], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "org.cbench.deadfn:libb", "file": "src/main/java/org/cbench/deadfn/libb/Codec.java", "lines": [59, 60], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```