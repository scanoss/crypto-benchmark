The application reaches one cryptographic use in its dependencies, and nothing in them is unreachable.

The call path runs from `app/main.py`: `main()` calls `run()`, which calls `liba.seal()`. That calls `libb.seal()`, then `libc.mac()`, which calls `hmac.new(KEY, data, hashlib.sha256)` at line 8 of `libc/libc/__init__.py`. This is an HMAC-SHA256 computation with a hardcoded key. `hashlib.sha256` is only passed as the digest constructor, so I counted it as part of the HMAC call, not as a separate hash use.

`liba` and `libb` contain no cryptography of their own. I did not count the `pip` package in the venv, since it is not one of the application's dependencies. I read the project's `liba`, `libb` and `libc` source directories directly, because the venv's site-packages listing came back empty. I did not read the installed copies.

```json
{"claims": [{"component": "cbench-depth3-libc", "file": "libc/__init__.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```