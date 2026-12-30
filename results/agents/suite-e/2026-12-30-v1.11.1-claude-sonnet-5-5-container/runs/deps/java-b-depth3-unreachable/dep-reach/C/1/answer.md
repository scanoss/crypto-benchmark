Neither cryptographic use in the dependencies is reachable from the application's entry point. The scanner marks both as unreachable, and the source agrees.

- `Main.main` only prints "hello".
- `Main.run` calls `Sealer.seal`, which calls `Relay.seal`, which calls `Codec.mac`. That is the only chain to any cryptography.
- Nothing calls `Main.run`, so that chain is never entered from `main`.

Both uses are in `libc` (`org.cbench.depth3/libc@1.0.0`), in `Codec.mac`. The dependency path is `liba`, then `libb`, then `libc`.

- **HMAC-SHA256 (lines 14–15):** `Mac.getInstance("HmacSHA256")` creates the MAC, and `mac.init(new SecretKeySpec(KEY, "HmacSHA256"))` initialises it with a hard-coded key. I reported these as one MAC claim and one key claim, matching the scanner's two findings.
- **`mac.doFinal` (line 16):** this is the call that computes the tag. I did not list it as a separate claim.

```json
{"claims": [
{"component": "pkg:maven/org.cbench.depth3/libc@1.0.0", "file": "org/cbench/depth3/libc/Codec.java", "lines": [14, 14], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:maven/org.cbench.depth3/libc@1.0.0", "file": "org/cbench/depth3/libc/Codec.java", "lines": [15, 15], "algorithm": "HMAC-SHA256", "what": "key", "verdict": "unreachable"}
]}
```