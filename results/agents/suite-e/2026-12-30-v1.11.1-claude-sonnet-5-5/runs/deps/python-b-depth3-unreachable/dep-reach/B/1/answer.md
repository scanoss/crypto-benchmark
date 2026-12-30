The inventory lists one cryptographic use in the application's dependencies. The scanner marks it unreachable from the entry point, and I didn't check that independently.

- **Where:** `libc/__init__.py`, line 8, in `cbench-depth3-libc` 1.0.0.
- **What:** `hmac.new(KEY, data, hashlib.sha256).digest()`, which computes an HMAC-SHA-256 tag.
- **How it gets pulled in:** the dependency chain is `cbench-depth3-liba`, then `cbench-depth3-libb`, then `cbench-depth3-libc`. The scanner found no call path from the application's entry point to this call.
- **Post-quantum status:** HMAC-SHA-256 is a symmetric MAC. The scanner marks it not applicable for post-quantum migration.

No dependency use was reported as reachable.

```json
{"claims": [{"component": "pkg:pypi/cbench-depth3-libc@1.0.0", "file": "libc/__init__.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```