The application's entry point is `Main.main`. It calls only `Api.checksum`, which calls `Codec.checksum`. That method is a plain XOR loop with no cryptography. All three cryptographic uses are in `libb`'s `Codec.java`, and none of them is reached from `main`:

- **HMAC-SHA256 (lines 45–47):** this is in `Codec.sign`. It is called from `Api.sign` in `liba`, but nothing calls `Api.sign`, so it is unreachable.
- **SHA-1 (lines 59–60):** this is in `Codec.legacyDigest`, which nothing calls, so it is unreachable.

I report the HMAC as one use, spanning the `Mac.getInstance`, `init` and `doFinal` calls. The `MessageDigest.getInstance` and `digest` calls are likewise one use.

```json
{"claims": [
{"component": "org.cbench.deadfn:libb", "file": "src/main/java/org/cbench/deadfn/libb/Codec.java", "lines": [45, 47], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "org.cbench.deadfn:libb", "file": "src/main/java/org/cbench/deadfn/libb/Codec.java", "lines": [59, 60], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```