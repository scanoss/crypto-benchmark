The inventory has one finding in the dependencies, and the scanner marks it reachable. I didn't open the source files, so I haven't checked that call chain myself.

- **Reachable:** `libc/__init__.py` line 8, in `cbench-depth3-libc` 1.0.0, computes an HMAC-SHA-256 tag with `hmac.new(KEY, data, hashlib.sha256).digest()`. The scanner's call chain is `liba.seal`, then `libb.seal`, then `libc.mac`, then `hmac.HMAC.digest`. The dependency path is `liba`, then `libb`, then `libc`.
- **Unreachable:** the inventory lists no cryptographic uses that the application never calls.

HMAC-SHA-256 is a symmetric primitive, so the scanner gives it no post-quantum status ("not_applicable"). I did not check how `KEY` is set.

```json
{"claims": [{"component": "pkg:pypi/cbench-depth3-libc@1.0.0", "file": "libc/__init__.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```