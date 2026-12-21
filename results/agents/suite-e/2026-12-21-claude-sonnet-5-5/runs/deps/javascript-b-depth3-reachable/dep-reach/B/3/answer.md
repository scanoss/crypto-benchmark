The inventory has one cryptographic use inside a dependency, and the application reaches it from its entry point.

It is an HMAC-SHA-256 call, `crypto.createHmac('sha256', KEY)`, at line 6 of `index.js` in `cbench-depth3-libc@1.0.0`. The call chain is:

- `cbench-depth3-app/index.main`
- `cbench-depth3-app/index.run`
- `cbench-depth3-liba/index.seal`
- `cbench-depth3-libb/index.seal`
- `cbench-depth3-libc/index.mac`
- `cbench-depth3-libc/index.digest`

The dependency path is liba → libb → libc, so libc is a transitive dependency three levels down.

I found no unreachable cryptography. HMAC-SHA-256 is a symmetric primitive, so the scanner marks it as not applicable for post-quantum status.

```json
{"claims": [{"component": "pkg:npm/cbench-depth3-libc@1.0.0", "file": "index.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```