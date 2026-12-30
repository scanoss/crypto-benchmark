The inventory lists one cryptographic use in the application's dependencies, and the application reaches it from its entry point. It is an HMAC-SHA-256 computation at line 6 of `index.js` in `cbench-depth3-libc@1.0.0`, which calls `crypto.createHmac('sha256', KEY)`.

The call path runs through three packages. `cbench-depth3-liba` calls `seal`, which calls `seal` in `cbench-depth3-libb`. That calls `mac` in `cbench-depth3-libc`, which calls `digest`.

I found no dependency crypto that the application never calls. HMAC-SHA-256 is not a post-quantum concern.

```json
{"claims": [{"component": "pkg:npm/cbench-depth3-libc@1.0.0", "file": "index.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```