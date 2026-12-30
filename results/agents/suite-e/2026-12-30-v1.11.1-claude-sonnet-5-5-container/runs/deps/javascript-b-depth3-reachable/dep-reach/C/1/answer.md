The scan found one cryptographic use in the dependencies, and the application reaches it from its entry point.

- **Use:** `cbench-depth3-libc@1.0.0`, `index.js` line 6. It calls `crypto.createHmac('sha256', KEY).update(data).digest()`, which computes an HMAC-SHA-256 tag inside the `mac` function.
- **Call path:** the inventory's call chain runs `cbench-depth3-liba` `seal`, then `cbench-depth3-libb` `seal`, then `cbench-depth3-libc` `mac`. The dependency path is liba → libb → libc.
- **Unreachable cryptography:** there is none. The inventory lists no other findings, and a grep of `liba`, `libb`, `app` and `dist` for "crypto" matched only the libc file.
- **What I checked:** I read `libc/index.js` and confirmed the call. The installed copy is at `app/node_modules/cbench-depth3-libc/index.js`. I took the reachability verdict from the inventory's call chain and did not trace it through the liba, libb or app source myself.
- **Post-quantum status:** the inventory marks it as not applicable. HMAC-SHA-256 is a symmetric primitive, so it is not a quantum-vulnerable public-key algorithm.

```json
{"claims": [{"component": "pkg:npm/cbench-depth3-libc@1.0.0", "file": "index.js", "lines": [6, 6], "algorithm": "HMAC-SHA-256", "what": "mac", "verdict": "reachable"}]}
```