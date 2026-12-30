All three cryptographic uses in the dependencies are unreachable from the application's entry point. I read the source to confirm the scanner's result.

`Main.main` calls only `Api.checksum`. That method calls `Codec.checksum`, which is a plain XOR loop and has no cryptography.

The three uses are all in `libb` (`org.cbench.deadfn:libb:1.0.0`), in `Codec.java`. `libb` reaches the application through `liba`.
- **Lines 15–16:** `Codec.sign` computes an HMAC-SHA256, using a `SecretKeySpec` built from a hardcoded key. `Api.sign` is the only caller, and nothing calls `Api.sign`.
- **Line 29:** `Codec.legacyDigest` computes a SHA-1 hash. Nothing calls it.

I reported the HMAC-SHA256 as two claims, because the scanner lists the `Mac.getInstance` call (line 15) and the key creation (line 16) separately.

```json
{"claims": [
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [15, 15], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [16, 16], "algorithm": "HMAC-SHA256", "what": "key", "verdict": "unreachable"},
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [29, 29], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```