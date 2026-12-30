The application never reaches any of the cryptography in its dependencies. It has one cryptographic use, and no call path from `main` runs it.

- `Main.main` only prints "hello", and `run.txt` shows the same output.
- `Main.run` calls `Sealer.seal`, which calls `Relay.seal`, which calls `Codec.mac`. That chain is real, but nothing calls `Main.run`, so it is dead code.
- The one cryptographic use is in `libc`, in `Codec.mac` (HMAC-SHA256): `Mac.getInstance("HmacSHA256")`, `init` with a hardcoded key, and `doFinal`. Those are lines 14–16 of `Codec.java`, so I report it as one claim. The verdict is unreachable.
- `liba` and `libb` only pass the call along and contain no cryptography of their own.
- HMAC-SHA256 is a symmetric primitive, so it is not itself a quantum-vulnerable algorithm.

```json
{"claims": [{"component": "pkg:maven/org.cbench.depth3/libc@1.0.0", "file": "src/main/java/org/cbench/depth3/libc/Codec.java", "lines": [14, 16], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```