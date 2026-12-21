The inventory lists one cryptographic use inside a dependency, and the application reaches it. It is an HMAC-SHA-256 call in `cbench-depth3-libc` (`index.js`, line 6).

The call chain from the entry point is `index.main`, `index.run`, `cbench-depth3-liba/index.seal`, `cbench-depth3-libb/index.seal`, `cbench-depth3-libc/index.mac`, and finally `cbench-depth3-libc/index.digest`. The dependency path is `liba`, then `libb`, then `libc`.

The inventory shows no dependency cryptography that the application never calls.

```json
{"claims": [{"component": "pkg:npm/cbench-depth3-libc@1.0.0", "file": "index.js", "lines": [6, 6], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```