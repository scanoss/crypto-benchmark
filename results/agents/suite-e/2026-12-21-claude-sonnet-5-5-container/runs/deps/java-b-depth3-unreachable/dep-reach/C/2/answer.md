The application never reaches the dependencies' cryptography from its entry point, so both uses are unreachable. They are both in `libc`, in `Codec.mac`:

- `Codec.java` line 14 creates an HMAC-SHA256 MAC with `Mac.getInstance("HmacSHA256")`.
- `Codec.java` line 15 builds the secret key for that MAC with `new SecretKeySpec(KEY, "HmacSHA256")`.

`Codec.mac` is called by `Relay.seal` in `libb`, which is called by `Sealer.seal` in `liba`. `Main.run` calls `Sealer.seal`. But `Main.main`, the entry point, only prints "hello" and never calls `run`. No path from `main` therefore reaches `Codec.mac`.

I read the source of all four modules (`app`, `liba`, `libb`, `libc`). The inventory found only these two uses and also marks both unreachable.

```json
{"claims": [
{"component": "pkg:maven/org.cbench.depth3/libc@1.0.0", "file": "org/cbench/depth3/libc/Codec.java", "lines": [14, 14], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:maven/org.cbench.depth3/libc@1.0.0", "file": "org/cbench/depth3/libc/Codec.java", "lines": [15, 15], "algorithm": "HMAC-SHA256", "what": "key", "verdict": "unreachable"}
]}
```