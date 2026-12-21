The inventory lists one cryptographic use in the dependencies, and the application's entry point never reaches it.

- **Where it is:** `index.js` line 6 in `cbench-depth3-libc@1.0.0`, which is a transitive dependency. The chain is liba → libb → libc.
- **What it does:** it computes an HMAC-SHA-256 tag with `crypto.createHmac('sha256', KEY).update(data).digest()`.
- **Why unreachable:** the scanner marks it unreachable. Its call chain contains only `cbench-depth3-libc/index.digest`, so no path from the application's entry point leads to it.

I did not read the source myself. This rests on the scanner's reachability flag and the call chain it reports.

Nothing in the dependencies is reachable. HMAC-SHA-256 is a symmetric primitive, and the scanner reports its post-quantum status as not applicable.

```json
{"claims": [{"component": "pkg:npm/cbench-depth3-libc@1.0.0", "file": "index.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```