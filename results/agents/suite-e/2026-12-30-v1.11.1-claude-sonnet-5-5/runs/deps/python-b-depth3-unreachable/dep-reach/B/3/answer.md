The inventory lists one cryptographic use in the application's dependencies, and the application never reaches it from its entry point.

- **What it is:** an HMAC-SHA-256 tag, computed with `hmac.new(KEY, data, hashlib.sha256).digest()` at `libc/__init__.py` line 8.
- **Where it sits:** in `cbench-depth3-libc@1.0.0`. That package is the end of a dependency chain: `cbench-depth3-liba` → `cbench-depth3-libb` → `cbench-depth3-libc`.
- **Reachability:** the scanner marks it unreachable. I took that from its reachability field and did not trace the call graph myself.
- **Post-quantum status:** HMAC-SHA-256 is a symmetric primitive, and the scanner marks it not applicable to the post-quantum migration.

No other dependency cryptography is reachable, because the inventory holds no other findings.

```json
{"claims": [{"component": "pkg:pypi/cbench-depth3-libc@1.0.0", "file": "libc/__init__.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```