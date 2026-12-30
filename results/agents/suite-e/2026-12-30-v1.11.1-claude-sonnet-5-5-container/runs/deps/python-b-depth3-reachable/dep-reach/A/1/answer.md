The application has one cryptographic use in its dependencies, and it is reachable.

The call chain runs from `app/main.py`: `main()` calls `run()`, which calls `liba.seal()`. That calls `libb.seal()`, which calls `libc.mac()`.

In `libc/__init__.py`, line 8 is `hmac.new(KEY, data, hashlib.sha256).digest()`. It computes an HMAC-SHA-256 with a hardcoded key.

`liba` and `libb` contain no cryptographic calls of their own. They only pass the data down. No other dependency is installed apart from `pip`, which I didn't examine. So there are no unreachable uses to report.

I read the installed copy in `venv/lib/python3.12/site-packages/libc/__init__.py`. The source copy in `libc/libc/__init__.py` has the same call, on line 17.

```json
{"claims": [{"component": "cbench-depth3-libc", "file": "libc/__init__.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```