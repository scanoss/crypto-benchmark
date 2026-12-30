The application's entry point is `Main.main`. It calls only `Api.checksum`, which calls `Codec.checksum`. That method is a plain XOR loop and does no cryptography.

Both of the dependency's cryptographic uses are therefore unreachable:

- **`Codec.sign`** (libb `Codec.java`, lines 15–17) computes HMAC-SHA256. The only caller is `Api.sign` in liba, and nothing in `Main` calls `Api.sign`. The `Mac.getInstance` call is on line 15, and I claim lines 15–17 as the use.
- **`Codec.legacyDigest`** (libb `Codec.java`, line 29) computes SHA-1 through `MessageDigest.getInstance`. Nothing calls this method at all.

I found no reachable cryptography. I only read the three source files and did not run the application or a call-graph tool. The reachability verdicts come from reading the code.

```json
{"claims": [
{"component": "org.cbench.deadfn:libb", "file": "src/main/java/org/cbench/deadfn/libb/Codec.java", "lines": [15, 17], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "org.cbench.deadfn:libb", "file": "src/main/java/org/cbench/deadfn/libb/Codec.java", "lines": [29, 30], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```