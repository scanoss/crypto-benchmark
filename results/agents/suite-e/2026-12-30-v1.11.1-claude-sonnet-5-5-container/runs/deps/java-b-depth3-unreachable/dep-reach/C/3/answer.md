The application's dependencies contain one cryptographic use, an HMAC-SHA256 computation, and `main` never reaches it.

`main` only prints "hello". The chain `Main.run`, then `Sealer.seal`, then `Relay.seal`, then `Codec.mac` does exist. But nothing calls `Main.run`, so no call path starts at the entry point. The scanner also marks both findings unreachable, and I confirmed that by reading the source of `Main`, `Sealer` and `Relay`.

All of it is in `libc@1.0.0`, which the application reaches through `liba` and then `libb`:
- **HMAC-SHA256:** `Mac.getInstance("HmacSHA256")` at line 14 of `Codec.java`. Unreachable.
- **Secret key:** the `SecretKeySpec` built for that MAC at line 15. Unreachable.

No dependency cryptography is reachable. Neither use involves a public-key algorithm, so neither is exposed to a quantum attack.

```json
{"claims": [
{"component": "pkg:maven/org.cbench.depth3/libc@1.0.0", "file": "org/cbench/depth3/libc/Codec.java", "lines": [14, 14], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:maven/org.cbench.depth3/libc@1.0.0", "file": "org/cbench/depth3/libc/Codec.java", "lines": [15, 15], "algorithm": "HMAC-SHA256", "what": "key", "verdict": "unreachable"}
]}
```