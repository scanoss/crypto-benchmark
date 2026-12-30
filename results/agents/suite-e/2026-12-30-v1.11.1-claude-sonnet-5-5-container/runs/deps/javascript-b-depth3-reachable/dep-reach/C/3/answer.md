The dependencies contain one cryptographic use, and the application reaches it from its entry point. I found nothing unreachable.

- **The use:** `cbench-depth3-libc@1.0.0` computes an HMAC-SHA-256 with `crypto.createHmac('sha256', KEY).update(data).digest()` at line 6 of `index.js`.
- **Call path:** `cbench-depth3-liba` `seal` calls `cbench-depth3-libb` `seal`. That calls `cbench-depth3-libc` `mac`, which calls `digest`.
- **Post-quantum status:** HMAC-SHA-256 is symmetric, so the inventory marks it not applicable to post-quantum migration.

I also searched the project's non-JSON files for other crypto calls. Only this call turned up, once in `app/node_modules/cbench-depth3-libc/index.js` and once in `libc/index.js`. I treated `libc/index.js` as the source copy of the same package rather than a second use. I did not read the entry point to confirm the path myself. The "reachable" verdict comes from the inventory's call chain.

```json
{"claims": [{"component": "pkg:npm/cbench-depth3-libc@1.0.0", "file": "index.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```