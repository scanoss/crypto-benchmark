The inventory has one cryptographic use in the dependencies, and the application never reaches it.

- **Unreachable:** `libc/__init__.py`, line 8, in `cbench-depth3-libc@1.0.0`. It computes an HMAC-SHA-256 tag with `hmac.new(KEY, data, hashlib.sha256).digest()`. The dependency chain is `liba` → `libb` → `libc`. The scanner found no call path from the application's entry point to this call.
- **Reachable:** none.

I took the reachability result from the scanner's inventory. I did not trace the call graph myself.

```json
{"claims": [{"component": "pkg:pypi/cbench-depth3-libc@1.0.0", "file": "libc/__init__.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```