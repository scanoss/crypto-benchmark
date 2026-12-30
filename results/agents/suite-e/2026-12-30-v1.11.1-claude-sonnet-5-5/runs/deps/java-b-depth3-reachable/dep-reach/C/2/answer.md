The inventory lists two cryptographic uses in the dependencies. Both are in `libc` 1.0.0, in `Codec.java`, and both are reachable from the application's entry point. The call chain is `liba.Sealer.seal`, then `libb.Relay.seal`, then `libc.Codec.mac`. `libc` is a transitive dependency three levels down. I took the reachability verdicts from the inventory and did not check the source myself.

- **HMAC-SHA256 (line 14):** `Mac.getInstance("HmacSHA256")` creates the MAC object.
- **HMAC key (line 15):** `new SecretKeySpec(KEY, "HmacSHA256")` builds the secret key that `mac.init` uses.

HMAC-SHA256 is a symmetric primitive, so it isn't a post-quantum migration concern. No dependency cryptography came back as unreachable.

```json
{"claims": [
{"component": "pkg:maven/org.cbench.depth3/libc@1.0.0", "file": "org/cbench/depth3/libc/Codec.java", "lines": [14, 14], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "reachable"},
{"component": "pkg:maven/org.cbench.depth3/libc@1.0.0", "file": "org/cbench/depth3/libc/Codec.java", "lines": [15, 15], "algorithm": "HMAC-SHA256", "what": "key", "verdict": "reachable"}
]}
```