Main calls only `Api.checksum`, which calls `Codec.checksum`. That method is an XOR loop and uses no cryptography. Neither `Api.sign` nor `Codec.legacyDigest` is reachable from `main`, so every crypto use in the dependencies is unreachable.

Both uses are in the `libb` dependency, in `Codec.java`:
- **Lines 45–47, HMAC-SHA256:** `Codec.sign` builds a `Mac` and calls `doFinal`. Only `Api.sign` calls it, and nothing calls `Api.sign`. Unreachable.
- **Lines 59–60, SHA-1:** `Codec.legacyDigest` calls `MessageDigest.getInstance("SHA-1")` and `digest`. Nothing calls it. Unreachable.

I read the source files only. I did not inspect the compiled jars.

```json
{"claims": [
{"component": "org.cbench.deadfn:libb", "file": "src/main/java/org/cbench/deadfn/libb/Codec.java", "lines": [45, 47], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "org.cbench.deadfn:libb", "file": "src/main/java/org/cbench/deadfn/libb/Codec.java", "lines": [59, 60], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```