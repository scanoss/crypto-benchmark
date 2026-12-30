The application reaches one cryptographic use in its dependencies, and nothing in them is unreachable.

The call chain is `Main.main` → `Main.run` → `Sealer.seal` (liba) → `Relay.seal` (libb) → `Codec.mac` (libc). `Codec.mac` computes an HMAC-SHA256 with a hardcoded key. It has two calls: `Mac.getInstance("HmacSHA256")` and `mac.init(...)`. Both are on the reachable path, so I report them as one use, with the `Mac.getInstance` call on line 14 as the start.

`Sealer` and `Relay` only pass the data along and do no cryptography themselves. I found no other cryptographic calls in any dependency.

```json
{"claims": [{"component": "libc", "file": "src/main/java/org/cbench/depth3/libc/Codec.java", "lines": [14, 16], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```