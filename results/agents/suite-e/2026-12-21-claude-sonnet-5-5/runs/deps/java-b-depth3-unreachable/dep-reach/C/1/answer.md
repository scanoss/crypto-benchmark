The application never reaches any of the cryptography in its dependencies. The dependencies contain two crypto uses, and both are unreachable.

`Main.main` only prints "hello". The method `Main.run` calls `Sealer.seal`, but nothing calls `run`. The chain below is therefore cut at the first step:

`Main.run` → `Sealer.seal` (liba) → `Relay.seal` (libb) → `Codec.mac` (libc)

Both uses are in `org/cbench/depth3/libc/Codec.java`, in `pkg:maven/org.cbench.depth3/libc@1.0.0`:
- **Line 14:** `Mac.getInstance("HmacSHA256")` creates an HMAC-SHA256 object.
- **Line 15:** `new SecretKeySpec(KEY, "HmacSHA256")` builds the HMAC key. It is passed to `mac.init` in the same call.

I read `Main.java` directly and searched the other modules for callers of `Sealer` and `Relay`. I did not open `Codec.java`, `Sealer.java` or `Relay.java` in full. The line numbers and API calls come from the scanner inventory, which also marks both findings unreachable.

```json
{"claims": [
{"component": "pkg:maven/org.cbench.depth3/libc@1.0.0", "file": "org/cbench/depth3/libc/Codec.java", "lines": [14, 14], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:maven/org.cbench.depth3/libc@1.0.0", "file": "org/cbench/depth3/libc/Codec.java", "lines": [15, 15], "algorithm": "HMAC-SHA256", "what": "key", "verdict": "unreachable"}
]}
```