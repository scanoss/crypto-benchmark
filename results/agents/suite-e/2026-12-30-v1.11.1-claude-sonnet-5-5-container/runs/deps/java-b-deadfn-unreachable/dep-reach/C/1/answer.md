None of the cryptography in the dependencies is reachable from the entry point. The scanner found three uses, all in `libb` (`org.cbench.deadfn:libb:1.0.0`), a transitive dependency reached through `liba`. I read the source to confirm.

`Main.main` calls only `Api.checksum`. That calls `Codec.checksum`, which is a plain XOR loop with no cryptography. The cryptographic methods in `Codec` are never called:

- **`Codec.sign` (lines 15–16):** It creates an HMAC-SHA256 `Mac` and a `SecretKeySpec` key. `Api.sign` wraps it, but nothing calls `Api.sign`.
- **`Codec.legacyDigest` (line 29):** It computes a SHA-1 digest. Nothing calls it, directly or through `liba`.

```json
{"claims": [
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [15, 15], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [16, 16], "algorithm": "HMAC-SHA256", "what": "key", "verdict": "unreachable"},
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [29, 29], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```