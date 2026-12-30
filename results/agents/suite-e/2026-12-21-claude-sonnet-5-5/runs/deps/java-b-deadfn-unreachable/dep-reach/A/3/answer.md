Line numbers in the combined output were offset by cat; in Codec.java, the real lines are: Mac at 14–16, SHA-1 at 28–29.

Main calls only `Api.checksum`, which calls `Codec.checksum`, and that is an XOR loop with no cryptography. `Api.sign` is never called from `main`, so the HMAC-SHA256 in `Codec.sign` is unreachable. `Codec.legacyDigest` (SHA-1) has no caller at all, so it is unreachable too. Neither dependency contains reachable cryptography.

Both uses are in `libb`, in `Codec.java`:
- The HMAC-SHA256 use is `Mac.getInstance`, `mac.init` and `mac.doFinal` in `sign`, lines 14–16.
- The SHA-1 use is `MessageDigest.getInstance` and `md.digest` in `legacyDigest`, lines 28–29.

```json
{"claims": [
{"component": "org.cbench.deadfn:libb", "file": "src/main/java/org/cbench/deadfn/libb/Codec.java", "lines": [14, 16], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "org.cbench.deadfn:libb", "file": "src/main/java/org/cbench/deadfn/libb/Codec.java", "lines": [28, 29], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```