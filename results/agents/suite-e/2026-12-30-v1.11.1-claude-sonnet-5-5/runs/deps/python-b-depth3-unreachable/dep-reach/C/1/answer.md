The dependencies contain one cryptographic use, and the application's entry point never reaches it.

- **The use:** `libc/libc/__init__.py` line 8, in the `cbench-depth3-libc` package, calls `hmac.new(KEY, data, hashlib.sha256)`. That is an HMAC-SHA-256 MAC, and it sits inside `libc.mac()`.
- **The chain that could reach it:** `liba.seal()` calls `libb.seal()`, which calls `libc.mac()`.
- **Why it's unreachable:** the entry point is `app/main.py`, and `main()` only prints "hello". The function `run()` is the only place that calls `liba.seal()`. Nothing calls `run()`, so no path from the entry point gets to the HMAC call.

The scanner's inventory also marks this finding as unreachable. I read the source files to confirm it.

```json
{"claims": [{"component": "pkg:pypi/cbench-depth3-libc@1.0.0", "file": "libc/__init__.py", "lines": [8, 8], "algorithm": "HMAC-SHA-256", "what": "mac", "verdict": "unreachable"}]}
```