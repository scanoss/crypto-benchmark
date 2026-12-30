The application's entry point is `main()`, which only prints "hello". `run()` is never called from it, so the chain `run` → `liba.seal` → `libb.seal` → `libc.mac` is never reached. The only cryptographic use in the dependencies is HMAC-SHA256 in `libc`, at `libc/__init__.py` line 8, and it is unreachable.

I read the installed packages in `venv/lib/python3.12/site-packages`. `liba` and `libb` only pass data down the chain and do no cryptography themselves.

```json
{"claims": [{"component": "cbench-depth3-libc", "file": "libc/__init__.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```