The application reaches one cryptographic use in its dependencies, and I found no unreachable ones.

The call chain is `app/main.py` `main()`, then `run()`, then `liba.seal`, then `libb.seal`, then `libc.mac`. In `libc/__init__.py`, line 8 calls `hmac.new(KEY, data, hashlib.sha256)`, which computes an HMAC-SHA256. That makes it reachable.

`liba` and `libb` only forward the call and do no cryptography of their own. I read the source files in the project's `liba`, `libb` and `libc` directories and did not diff them against the installed copies in `venv/.../site-packages`. I also left out `pip`, which is in the venv but isn't one of the application's dependencies.

```json
{"claims": [{"component": "cbench-depth3-libc", "file": "libc/__init__.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```