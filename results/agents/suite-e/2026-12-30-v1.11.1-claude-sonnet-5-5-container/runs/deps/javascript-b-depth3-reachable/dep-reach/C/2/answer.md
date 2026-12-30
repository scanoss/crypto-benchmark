The dependencies contain one cryptographic use, and the application reaches it. I found no unreachable cryptography.

The call path runs from `app/index.js` (`main` → `run`) through three packages:
1. `cbench-depth3-liba` calls `seal`.
2. `cbench-depth3-libb` calls `seal`.
3. `cbench-depth3-libc` calls `mac`, which runs `crypto.createHmac('sha256', KEY).update(data).digest()` at line 6 of `index.js`.

The inventory scanner reported this one finding. I checked it against the source of `app/index.js` and the three dependency `index.js` files. HMAC-SHA-256 is a symmetric MAC, so it has no post-quantum concern.

```json
{"claims": [{"component": "pkg:npm/cbench-depth3-libc@1.0.0", "file": "index.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```