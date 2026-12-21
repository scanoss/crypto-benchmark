The application reaches one cryptographic use in its dependencies. It is an HMAC-SHA256 call in `libc`, and the entry point runs it. I found no unreachable cryptography.

The call path is:
- `app/main.py` `main()` calls `run()`, which calls `liba.seal`.
- `liba.seal` calls `libb.seal`.
- `libb.seal` calls `libc.mac`.
- `libc.mac` is at line 8 of `libc/__init__.py`. It calls `hmac.new(KEY, data, hashlib.sha256)`, which computes an HMAC with SHA-256 under a hard-coded key.

`liba` and `libb` only pass the data along and contain no cryptographic calls of their own. I read the installed copies in `venv/lib/python3.12/site-packages`. The only other installed package is `pip`, which I did not inspect.

I report it as one HMAC claim rather than a separate SHA-256 claim, because the hash is only an argument to that call.

```json
{"claims": [{"component": "cbench-depth3-libc", "file": "libc/__init__.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```