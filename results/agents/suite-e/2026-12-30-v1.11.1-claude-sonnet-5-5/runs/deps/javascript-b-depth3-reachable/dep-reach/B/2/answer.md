The inventory has one cryptographic use in the dependencies, and the application reaches it from its entry point. It is an HMAC-SHA-256 call at `index.js` line 6 in `cbench-depth3-libc@1.0.0`: `crypto.createHmac('sha256', KEY).update(data).digest()`.

The call chain runs through three packages: `cbench-depth3-liba` `seal`, then `cbench-depth3-libb` `seal`, then `cbench-depth3-libc` `mac` and `digest`.

No dependency cryptography is marked unreachable. HMAC-SHA-256 is a symmetric primitive, so the scanner reports its post-quantum status as not applicable.

```json
{"claims": [{"component": "pkg:npm/cbench-depth3-libc@1.0.0", "file": "index.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```