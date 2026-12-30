The dependencies contain one cryptographic use, and the application reaches it from its entry point.

- **What it is:** `crypto.createHmac('sha256', KEY).update(data).digest()` at line 6 of `index.js` in `cbench-depth3-libc@1.0.0`. It computes an HMAC-SHA-256 tag.
- **How it is reached:** the inventory gives the call chain `cbench-depth3-liba` `seal`, then `cbench-depth3-libb` `seal`, then `cbench-depth3-libc` `mac` and `digest`. The dependency path is liba, then libb, then libc.
- **Unreachable uses:** none. A text search of the project's JavaScript and TypeScript files for crypto calls found no others. The only other match was `libc/index.js`, which is a copy of the same file outside `node_modules`. I did not report it as a separate use, because it is not an installed dependency.
- **Post-quantum status:** HMAC-SHA-256 is symmetric, so the inventory marks it not applicable for post-quantum migration.

I took the reachability verdict from the scanner's call chain. I didn't trace the call path through the source myself.

```json
{"claims": [{"component": "pkg:npm/cbench-depth3-libc@1.0.0", "file": "index.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```