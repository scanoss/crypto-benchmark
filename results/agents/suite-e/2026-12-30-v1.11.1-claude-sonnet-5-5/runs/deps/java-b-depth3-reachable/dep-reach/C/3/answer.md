The inventory shows two cryptographic uses in the dependencies. Both are in `libc` and both are reachable. The path goes through `liba` and `libb`: `Sealer.seal` calls `Relay.seal`, which calls `Codec.mac`. I did not check whether the application's entry point calls `Sealer.seal`. I relied on the scanner's reachability flag for that.

- **HMAC-SHA256:** `Codec.java` line 14 calls `Mac.getInstance("HmacSHA256")`. It is reachable.
- **Secret key:** `Codec.java` line 15 builds a `SecretKeySpec` for HmacSHA256 and passes it to `mac.init`. It is reachable.

No uses were flagged as unreachable. HMAC-SHA256 is a symmetric primitive, so it is not a post-quantum migration concern.

```json
{"claims": [
{"component": "pkg:maven/org.cbench.depth3/libc@1.0.0", "file": "org/cbench/depth3/libc/Codec.java", "lines": [14, 14], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "reachable"},
{"component": "pkg:maven/org.cbench.depth3/libc@1.0.0", "file": "org/cbench/depth3/libc/Codec.java", "lines": [15, 15], "algorithm": "HMAC-SHA256", "what": "key", "verdict": "reachable"}
]}
```