The inventory lists two cryptographic uses in the dependencies. The application reaches both of them. It never calls none of the dependency crypto it contains.

Both uses are in `org.cbench.depth3:libc@1.0.0`, in `org/cbench/depth3/libc/Codec.java`. The call path to each one runs from the application through `liba`, then `libb`, to `libc`:
`Sealer.seal` → `Relay.seal` → `Codec.mac`.

- **Line 14:** `Mac.getInstance("HmacSHA256")` creates an HMAC-SHA256 MAC. This is reachable.
- **Line 15:** `new SecretKeySpec(KEY, "HmacSHA256")` builds the secret key for that MAC. This is reachable.

The inventory reports no unreachable cryptography in the dependencies.

Both uses are symmetric: HMAC-SHA256 is a MAC, and the key is a secret key. Neither relies on public-key cryptography, so neither is exposed to a quantum attack on RSA or elliptic curves. The inventory marks both as not applicable for post-quantum status.

```json
{"claims": [
{"component": "pkg:maven/org.cbench.depth3/libc@1.0.0", "file": "org/cbench/depth3/libc/Codec.java", "lines": [14, 14], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "pkg:maven/org.cbench.depth3/libc@1.0.0", "file": "org/cbench/depth3/libc/Codec.java", "lines": [15, 15], "algorithm": "HMAC", "what": "key", "verdict": "reachable"}
]}
```