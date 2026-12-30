The inventory lists one cryptographic use in the dependencies, and the scanner marks it reachable. I didn't open the source to check the call chain myself, so the verdict rests on the scanner's call chain.

- **Use:** an HMAC-SHA-256 tag, computed with `hmac.new(KEY, data, hashlib.sha256).digest()`. It is at `libc/__init__.py` line 8, in the package `cbench-depth3-libc` 1.0.0.
- **Call path:** `liba.seal`, then `libb.seal`, then `libc.mac`, then `hmac.HMAC.digest`. The dependency path is `liba`, then `libb`, then `libc`.
- **Post-quantum status:** HMAC-SHA-256 is a symmetric primitive, so the scanner marks it not applicable for the post-quantum migration.
- **Unreachable cryptography:** the inventory has no other findings, so I found nothing the application never calls.

```json
{"claims": [{"component": "pkg:pypi/cbench-depth3-libc@1.0.0", "file": "libc/__init__.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```