I found three cryptographic uses in the dependencies, and the application's entry point reaches none of them. All three are in `Codec.java` in `libb`, which `liba` pulls in. I read the source to check the scanner's "unreachable" result.

- `Main.main` calls only `Api.checksum`. That calls `Codec.checksum`, which is a plain XOR loop and does no cryptography.
- `Api.sign` calls `Codec.sign`, which is the HMAC-SHA256 code. Nothing calls `Api.sign`, so that code never runs.
- `Codec.legacyDigest` uses SHA-1. Nothing calls it at all.

The `SecretKeySpec` at line 16 is the HMAC key material, so it goes with the HMAC call and is also unreachable.

```json
{"claims": [
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [15, 15], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [16, 16], "algorithm": "HMAC-SHA256", "what": "key", "verdict": "unreachable"},
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [29, 29], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```