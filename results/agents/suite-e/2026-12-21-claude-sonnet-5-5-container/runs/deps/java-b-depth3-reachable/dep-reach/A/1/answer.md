The application reaches one cryptographic use in its dependencies, and it never calls any other.

The call path is `Main.main`, then `Main.run`, `Sealer.seal` (liba), `Relay.seal` (libb) and `Codec.mac` (libc). `Codec.mac` computes an HMAC-SHA256 over the input. Its key is the hardcoded string "cbench-suite-b-key".

The three dependencies are liba, libb and libc, and I read the source of all three. liba and libb only pass the data along. Only libc, in `Codec.java`, calls cryptography. It has no other crypto call, so there is nothing unreachable to report.

The call spans lines 14–16. The `Mac.getInstance` call is on line 14 and `mac.init(new SecretKeySpec(...))` is on line 15. The `doFinal` call is on line 16, which I inferred from the earlier listing rather than grepping for it.

```json
{"claims": [{"component": "org.cbench.depth3:libc:1.0.0", "file": "src/main/java/org/cbench/depth3/libc/Codec.java", "lines": [14, 16], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```