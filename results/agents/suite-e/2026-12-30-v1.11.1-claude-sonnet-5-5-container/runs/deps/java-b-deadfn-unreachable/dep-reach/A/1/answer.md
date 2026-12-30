Main calls only `Api.checksum`, which calls `Codec.checksum`. That method is an XOR loop and uses no cryptography. So nothing in the dependencies is reachable from the entry point. The cryptographic calls in `libb` are never run.

I read the application's `Main` and the source of both dependencies, `liba` and `libb`. The call path is `Main.main` → `Api.checksum` → `Codec.checksum`.

Unreachable uses, both in `libb` (`org.cbench.deadfn:libb:1.0.0`, file `src/main/java/org/cbench/deadfn/libb/Codec.java`):
- **HMAC-SHA256, lines 45–47.** `Codec.sign` creates and runs a `Mac`. Only `Api.sign` calls it, and nothing in the application calls `Api.sign`.
- **SHA-1, lines 59–60.** `Codec.legacyDigest` computes a `MessageDigest`. Nothing calls it at all.

`liba` has no cryptography of its own. Its `Api` class only passes calls through to `Codec`.

```json
{"claims": [
{"component": "org.cbench.deadfn:libb:1.0.0", "file": "src/main/java/org/cbench/deadfn/libb/Codec.java", "lines": [45, 47], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "org.cbench.deadfn:libb:1.0.0", "file": "src/main/java/org/cbench/deadfn/libb/Codec.java", "lines": [59, 60], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```