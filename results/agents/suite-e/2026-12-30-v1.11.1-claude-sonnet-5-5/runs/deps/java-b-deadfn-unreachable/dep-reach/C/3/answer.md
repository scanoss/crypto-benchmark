None of the cryptography in the dependencies is reachable from the application's entry point. I read the source to check the scanner's "unreachable" label, and it holds.

The application's `main` in `Main.java` calls only `Api.checksum`. In `liba`, that forwards to `Codec.checksum` in `libb`, which XORs the bytes together and uses no cryptography.

The scanner found three uses, all in `libb` (`pkg:maven/org.cbench.deadfn/libb@1.0.0`, file `org/cbench/deadfn/libb/Codec.java`):

- **Line 15:** `Mac.getInstance("HmacSHA256")` in `Codec.sign`. `Api.sign` in `liba` calls `Codec.sign`, but nothing in the application calls `Api.sign`.
- **Line 16:** `new SecretKeySpec(KEY, "HmacSHA256")` in `Codec.sign`. It is the HMAC key built in the same method, so it is unreachable for the same reason.
- **Line 29:** `MessageDigest.getInstance("SHA-1")` in `Codec.legacyDigest`. Nothing in the application or in `liba` calls it.

```json
{"claims": [
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [15, 15], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [16, 16], "algorithm": "HMAC-SHA256", "what": "key", "verdict": "unreachable"},
{"component": "pkg:maven/org.cbench.deadfn/libb@1.0.0", "file": "org/cbench/deadfn/libb/Codec.java", "lines": [29, 29], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```