The application never reaches the only cryptographic use in its dependencies.

- `app/main.py` has the entry point. `main()` only prints "hello".
- `run()` calls `liba.seal`, which calls `libb.seal`, which calls `libc.mac`. Nothing calls `run()`, so that chain never runs.
- The one use is in `libc/__init__.py`, line 8: `hmac.new(KEY, data, hashlib.sha256).digest()`. It is an HMAC-SHA256 with a hardcoded key, and it is **unreachable**.
- `liba` and `libb` only pass the call along. They make no cryptographic calls of their own.

I read the source of the three libraries and the application. I did not inspect `pip`, which is also in the virtual environment. Bash was denied partway through, so I used file reads and globs instead.

```json
{"claims": [{"component": "cbench-depth3-libc", "file": "libc/__init__.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```