The inventory shows one cryptographic use in the dependencies. The application reaches it from its entry point.

- **Where:** `libc/__init__.py`, line 8, in `pkg:pypi/cbench-depth3-libc@1.0.0`.
- **What it does:** `hmac.new(KEY, data, hashlib.sha256).digest()` computes an HMAC-SHA-256 tag.
- **How it is reached:** the call chain is `liba.seal`, then `libb.seal`, then `libc.mac`, then `hmac.HMAC.digest`. The dependency path is liba → libb → libc.
- **Unreachable uses:** the inventory lists none.
- **Quantum status:** HMAC-SHA-256 is a symmetric primitive, so the scanner marks it as not applicable for post-quantum migration.

```json
{"claims": [{"component": "pkg:pypi/cbench-depth3-libc@1.0.0", "file": "libc/__init__.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```