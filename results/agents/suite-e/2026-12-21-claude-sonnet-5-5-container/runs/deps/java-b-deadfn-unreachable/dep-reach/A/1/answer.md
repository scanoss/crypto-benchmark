The application reaches none of the cryptography in its dependencies. `Main.main` calls only `Api.checksum`, which calls `Codec.checksum`. That method is an XOR loop and uses no cryptography.

The dependencies are `liba` and `libb`, and `libb` holds two cryptographic uses. I read the source and did not run anything. Neither use has a call path from `main`:

- **HMAC-SHA256** in `libb`'s `Codec.java`, lines 45–47, in `Codec.sign`. Only `Api.sign` in `liba` calls it, and nothing calls `Api.sign`, so it is unreachable.
- **SHA-1** in `libb`'s `Codec.java`, lines 59–60, in `Codec.legacyDigest`. Nothing calls it, so it is unreachable.

The file paths are relative to the `libb` dependency root. I used the package URL `pkg:maven/org.cbench.deadfn/libb@1.0.0` as the component.

```json
{"claims": [
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "src/main/java/org/cbench/deadfn/libb/Codec.java", "lines": [45, 47], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "src/main/java/org/cbench/deadfn/libb/Codec.java", "lines": [59, 60], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```