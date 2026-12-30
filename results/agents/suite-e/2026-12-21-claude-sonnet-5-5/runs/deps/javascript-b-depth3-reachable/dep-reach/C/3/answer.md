The application's dependencies contain one cryptographic use, and the application reaches it from its entry point.

- **The use:** `index.js` line 6 in `cbench-depth3-libc@1.0.0` calls `crypto.createHmac('sha256', KEY).update(data).digest()`. That computes an HMAC-SHA-256 tag.
- **The call path:** The inventory gives the chain `app index.main`, `app index.run`, `liba seal`, `libb seal`, `libc mac`, `libc digest`. The packages nest as liba, then libb, then libc.
- **Nothing unreachable:** I found no other cryptographic call in any dependency. A text search of the `.js` files for `crypto`, `createHash`, `createHmac`, `sign` and `cipher` matched only this line. It also matched the same file's copy in `libc/index.js`, which sits outside `node_modules`. I report that copy as the same use, not a second one.
- **What I checked:** I took the call chain from the inventory and did not trace it through the source myself.
- **Post-quantum:** HMAC-SHA-256 is a symmetric primitive, so it is not affected by the post-quantum migration.

```json
{"claims": [{"component": "pkg:npm/cbench-depth3-libc@1.0.0", "file": "index.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```