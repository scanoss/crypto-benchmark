The application's `main` calls `Api.sign`, which calls `Codec.sign`. I read all three source files and the classpath. There are three dependencies: `app` (the application), `liba` and `libb`. I did not build or run anything.

- **Reachable:** `Codec.sign` in `libb` computes an HMAC-SHA256. It uses `Mac.getInstance("HmacSHA256")` at line 15, `mac.init(...)` at line 16 and `mac.doFinal(...)` at line 17. I made it one claim, covering lines 15–17.
- **Unreachable:** `Codec.legacyDigest` in `libb` computes a SHA-1 hash at line 29, with `md.digest` at line 30. Nothing calls it. `Api` only calls `Codec.sign` and `Codec.checksum`, and `Main` only calls `Api.sign`. I made it one claim, covering lines 29–30.
- **Not a cryptographic use:** `Codec.checksum` is a plain XOR loop. `Api.checksum` just calls it, and `Api.sign` only delegates to `Codec.sign`. I reported none of these.

The `libb` component name is a guess from the Maven coordinates `org.cbench.deadfn:libb:1.0.0`. The file paths are relative to the `libb` source root.

```json
{"claims": [
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "libb/src/main/java/org/cbench/deadfn/libb/Codec.java", "lines": [15, 17], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "libb/src/main/java/org/cbench/deadfn/libb/Codec.java", "lines": [29, 30], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```