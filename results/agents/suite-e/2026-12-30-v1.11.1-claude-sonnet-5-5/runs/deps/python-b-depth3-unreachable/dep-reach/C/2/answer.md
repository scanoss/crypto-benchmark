The dependencies contain one cryptographic use, and the application's entry point never reaches it.

- **The use:** `libc/__init__.py` line 8 computes an HMAC-SHA-256 tag with `hmac.new(KEY, data, hashlib.sha256).digest()`. It belongs to `cbench-depth3-libc`.
- **The chain that leads to it:** `run()` in `app/main.py` calls `liba.seal`, which calls `libb.seal`, which calls `libc.mac`, which runs the HMAC.
- **Why it is unreachable:** the entry point is `main()`, which only prints "hello". Nothing calls `run()`, so the chain never starts. The scanner also marks this finding unreachable.

HMAC-SHA-256 is a symmetric primitive, so it is not a post-quantum migration concern.

I found no other cryptographic use in the application's dependencies. The scanner reported only this one finding. I read the source of `app/main.py` and of `liba`, `libb` and `libc`.

```json
{"claims": [{"component": "pkg:pypi/cbench-depth3-libc@1.0.0", "file": "libc/__init__.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```