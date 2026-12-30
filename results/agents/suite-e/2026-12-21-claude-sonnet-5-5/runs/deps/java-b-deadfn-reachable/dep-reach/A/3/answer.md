The application's entry point reaches one cryptographic use in its dependencies and never reaches another. I read the source of all three modules. I didn't run anything.

- **Reachable:** `Main.main` calls `Api.sign`, which calls `Codec.sign` in libb. That method computes HMAC-SHA256 through `Mac.getInstance("HmacSHA256")`, `mac.init(...)` and `mac.doFinal(...)` at lines 15–17.
- **Unreachable:** `Codec.legacyDigest` computes SHA-1 with `MessageDigest.getInstance("SHA-1")` and `md.digest(...)` at lines 29–30. Nothing in `Api` or `Main` calls it.
- **Not cryptographic:** `Codec.checksum` is a plain XOR loop, so I didn't report it.

I reported the HMAC at lines 15–17, the span of its three calls, as one claim. The component name for libb is my guess from the module layout: `org.cbench.deadfn:libb`.

```json
{"claims": [
{"component": "org.cbench.deadfn:libb", "file": "src/main/java/org/cbench/deadfn/libb/Codec.java", "lines": [15, 17], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "org.cbench.deadfn:libb", "file": "src/main/java/org/cbench/deadfn/libb/Codec.java", "lines": [29, 30], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```