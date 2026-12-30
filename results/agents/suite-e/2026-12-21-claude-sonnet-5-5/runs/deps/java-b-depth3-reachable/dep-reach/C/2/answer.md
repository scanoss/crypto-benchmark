Both findings in the dependencies are reachable from the entry point. They sit in `libc` at `org/cbench/depth3/libc/Codec.java`, and I found no cryptographic use in any dependency that the application never calls.

The call path for both is `Main.run`, then `Sealer.seal` in `liba`, then `Relay.seal` in `libb`, then `Codec.mac` in `libc`. I took the scanner's findings and call chains as given and did not open the source files myself.

- **Line 14:** `Mac.getInstance("HmacSHA256")` creates an HMAC-SHA256 MAC object.
- **Line 15:** `new SecretKeySpec(KEY, "HmacSHA256")` builds the secret key for that MAC.

```json
{"claims": [{"component": "pkg:maven/org.cbench.depth3/libc@1.0.0", "file": "org/cbench/depth3/libc/Codec.java", "lines": [14, 14], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "reachable"}, {"component": "pkg:maven/org.cbench.depth3/libc@1.0.0", "file": "org/cbench/depth3/libc/Codec.java", "lines": [15, 15], "algorithm": "HMAC-SHA256", "what": "key", "verdict": "reachable"}]}
```