Main calls only `Api.sign`, and that calls `Codec.sign`. `Codec.sign` uses HMAC-SHA256, so that use is reachable. `Codec.legacyDigest` uses SHA-1. Nothing calls it, so it is unreachable. `Codec.checksum` is reachable from `Api` but is a plain XOR and not cryptography.

I read the sources of the two dependencies: `liba` (`Api.java`) and `libb` (`Codec.java`). I also read the application's `Main.java`. I didn't open `classpath.txt` or `run.txt`, so I haven't confirmed the packaged artifacts match these sources.

- **`Codec.sign`, lines 15–17:** it builds an HmacSHA256 MAC and calls `doFinal`. I report it as one claim over lines 15–17, which covers `Mac.getInstance`, `init` and `doFinal`.
- **`Codec.legacyDigest`, lines 29–30:** it computes a SHA-1 digest. It's dead code, and no other dependency source calls it.

The component names below are the Maven module names, `libb`. I didn't read the group IDs from the POMs.

```json
{"claims": [
{"component": "libb", "file": "src/main/java/org/cbench/deadfn/libb/Codec.java", "lines": [15, 17], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "libb", "file": "src/main/java/org/cbench/deadfn/libb/Codec.java", "lines": [29, 30], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```