The application's `main` calls `Api.sign`, which calls `Codec.sign`. I found two cryptographic uses in the dependencies, both in `libb` (`org.cbench.deadfn:libb`, file `Codec.java`). I read the three source files and didn't run anything.

- **Reachable:** `Codec.sign` computes HMAC-SHA256 with `Mac.getInstance("HmacSHA256")`, `mac.init` and `mac.doFinal`. The call path is `Main.main` → `Api.sign` → `Codec.sign`. I reported the whole method body, lines 15–17, as one claim.
- **Unreachable:** `Codec.legacyDigest` computes SHA-1 with `MessageDigest.getInstance("SHA-1")` and `md.digest`, at lines 29–30. Nothing calls it, including `Api` and `Main`.

`Codec.checksum` is an XOR loop, not cryptography, so I left it out. `liba` has no cryptographic calls of its own. It only passes calls through to `libb`.

```json
{"claims": [
{"component": "org.cbench.deadfn:libb", "file": "src/main/java/org/cbench/deadfn/libb/Codec.java", "lines": [15, 17], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "org.cbench.deadfn:libb", "file": "src/main/java/org/cbench/deadfn/libb/Codec.java", "lines": [29, 30], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```