The dependencies contain one cryptographic use, and the application reaches it from its entry point. I confirmed this two ways. The inventory lists a single finding, and a search of the `node_modules` JavaScript files found no other crypto calls. No dependency crypto is unreachable.

- **The use:** `cbench-depth3-libc@1.0.0`, `index.js` line 6, calls `crypto.createHmac('sha256', KEY).update(data).digest()`. That computes an HMAC-SHA-256 tag.
- **How it is reached:** the inventory's call chain runs `app index.main` → `index.run` → `liba.seal` → `libb.seal` → `libc.mac` → `libc.digest`. I took this chain from the inventory and did not trace it through the source myself.
- **Post-quantum status:** the scanner reports it as not applicable.

```json
{"claims": [{"component": "pkg:npm/cbench-depth3-libc@1.0.0", "file": "index.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```