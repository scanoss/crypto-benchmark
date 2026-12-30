Main calls `Api.sign`, which calls `Codec.sign`. That makes the HMAC-SHA256 use reachable. `Codec.legacyDigest` (SHA-1) is never called from anywhere, so it is unreachable. I read the sources of the app and both libraries (liba and libb) and traced the calls by hand. I did not run anything.

I report two uses in the dependencies:

- **HMAC-SHA256, reachable.** `libb` `Codec.sign` (lines 45–47) is reached through `Main.main` → `Api.sign` → `Codec.sign`.
- **SHA-1, unreachable.** `libb` `Codec.legacyDigest` (lines 59–60) is not called by `Main` or by `Api`.

`Codec.checksum` is an XOR loop, not a cryptographic operation, so I left it out.

```json
{"claims": [
{"component": "org.cbench.deadfn:libb:1.0.0", "file": "src/main/java/org/cbench/deadfn/libb/Codec.java", "lines": [45, 47], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "org.cbench.deadfn:libb:1.0.0", "file": "src/main/java/org/cbench/deadfn/libb/Codec.java", "lines": [59, 60], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```