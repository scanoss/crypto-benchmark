The dependencies contain one cryptographic use, and the application reaches it from its entry point. I found nothing unreachable.

The call is an HMAC-SHA-256 tag in `libc/__init__.py` at line 8, in the package `cbench-depth3-libc`. I read the source to confirm the path:
- `app/main.py` runs `main()`, which calls `run()`, which calls `liba.seal`.
- `liba.seal` calls `libb.seal`, which calls `libc.mac`.
- `libc.mac` runs `hmac.new(KEY, data, hashlib.sha256).digest()`.

HMAC-SHA-256 is a symmetric MAC, so it isn't a post-quantum migration concern. The inventory lists this one finding and no others in the dependencies.

```json
{"claims": [{"component": "pkg:pypi/cbench-depth3-libc@1.0.0", "file": "libc/__init__.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```