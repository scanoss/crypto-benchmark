I read the dependency's source to check the scanner's reachability results against the entry point. All three uses in `libb` are unreachable.

`Main.main` calls only `Api.checksum`, which calls `Codec.checksum`. That method is a plain XOR loop and does no cryptography. Nothing calls `Api.sign` or `Codec.legacyDigest`, and `Api.sign` is the only caller of `Codec.sign`.

- **Unreachable:** `Codec.sign` uses HMAC-SHA256 and a `SecretKeySpec`. Only `Api.sign` reaches it, and no one calls that.
- **Unreachable:** `Codec.legacyDigest` uses SHA-1. Nothing calls it.

The scanner found no other cryptography in the dependencies.

```json
{"claims": [
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [15, 15], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [16, 16], "algorithm": "HMAC-SHA256", "what": "key", "verdict": "unreachable"},
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [29, 29], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```