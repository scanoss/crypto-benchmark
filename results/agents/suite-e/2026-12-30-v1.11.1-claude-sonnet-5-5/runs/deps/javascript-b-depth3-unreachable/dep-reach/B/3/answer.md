I found one cryptographic use in the dependencies, and the application never reaches it.

- **Where it is:** `index.js`, line 6, in `cbench-depth3-libc@1.0.0`. It's an HMAC-SHA-256 call (`crypto.createHmac('sha256', KEY)`).
- **How it's pulled in:** The dependency chain is `cbench-depth3-liba` → `cbench-depth3-libb` → `cbench-depth3-libc`.
- **Reachability:** The scanner marks the call unreachable, so I've set the verdict to "unreachable". I took that from the scanner's reachability field and didn't trace the call path myself.
- **Post-quantum status:** HMAC-SHA-256 is a symmetric primitive, and the scanner reports its post-quantum status as not applicable.

No dependency cryptography is reachable from the entry point.

```json
{"claims": [{"component": "pkg:npm/cbench-depth3-libc@1.0.0", "file": "index.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```