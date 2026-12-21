The application never reaches any of the cryptography in its dependencies. The inventory found two uses, both in `libc` 1.0.0, and both are unreachable.

`Main.main` only prints "hello". `Main.run` calls `Sealer.seal`, which leads through `libb`'s `Relay.seal` to `Codec.mac` in `libc`. Nothing calls `run`, so that chain never starts from the entry point. I read `Main.java` and `Relay.java`. I did not open `Sealer` or `Codec`. The link from `Sealer` to `Relay` comes from the scanner's dependency path.

The two uses are in `org/cbench/depth3/libc/Codec.java`:
- **Line 14:** `Mac.getInstance("HmacSHA256")` creates an HMAC-SHA256 object.
- **Line 15:** `new SecretKeySpec(KEY, "HmacSHA256")` builds the HMAC secret key. I listed it as an HMAC-SHA256 key.

```json
{"claims": [
{"component": "pkg:maven/org.cbench.depth3/libc@1.0.0", "file": "org/cbench/depth3/libc/Codec.java", "lines": [14, 14], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:maven/org.cbench.depth3/libc@1.0.0", "file": "org/cbench/depth3/libc/Codec.java", "lines": [15, 15], "algorithm": "HMAC-SHA256", "what": "key", "verdict": "unreachable"}
]}
```