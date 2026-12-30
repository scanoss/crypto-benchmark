I found three cryptographic uses in the dependencies. The application reaches none of them from its entry point.

`Main.main` calls only `Api.checksum`, in `liba`. That calls `Codec.checksum` in `libb`, which is an XOR loop and does no cryptography.

- **`Codec.sign` (lines 15–16):** It computes an HMAC-SHA256, using a `Mac` and a `SecretKeySpec`. It is called by `Api.sign`, but nothing calls `Api.sign`, so it is unreachable.
- **`Codec.legacyDigest` (line 29):** It computes a SHA-1 digest. Nothing calls it, so it is unreachable.

The inventory tool reported the same three findings, all marked unreachable. I confirmed the call paths by reading `Main.java`, `Api.java` and `Codec.java`.

The SecretKeySpec call on line 16 is key material rather than an algorithm. I report it as `key`, on its own line and apart from the HMAC call on line 15.

```json
{"claims": [
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [15, 15], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [16, 16], "algorithm": "HMAC-SHA256", "what": "key", "verdict": "unreachable"},
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [29, 29], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```