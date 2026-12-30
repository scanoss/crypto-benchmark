The inventory has one cryptographic use inside the dependencies, and the scanner marks it unreachable. I didn't check the call path myself. The verdict comes from the scanner's reachability field.

- **Where it is:** `index.js` line 6 in `cbench-depth3-libc@1.0.0`.
- **What it does:** `crypto.createHmac('sha256', KEY).update(data).digest()` computes an HMAC-SHA-256 tag.
- **How it is pulled in:** the application depends on `cbench-depth3-liba`, which depends on `cbench-depth3-libb`, which depends on `cbench-depth3-libc`.
- **Reachability:** the scanner reports that no call path from the application's entry point runs this call.
- **Post-quantum status:** the scanner reports it as not applicable. HMAC-SHA-256 is a symmetric primitive.

No dependency crypto is reported as reachable.

```json
{"claims": [{"component": "pkg:npm/cbench-depth3-libc@1.0.0", "file": "index.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```