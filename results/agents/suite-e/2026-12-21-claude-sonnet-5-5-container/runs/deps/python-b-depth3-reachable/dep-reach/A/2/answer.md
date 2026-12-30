The application's entry point reaches one cryptographic use in its dependencies, and no dependency crypto is unreachable.

The call path runs through all three installed packages:
- `app/main.py` calls `main()`, which calls `run()`, which calls `liba.seal`.
- `liba.seal` calls `libb.seal`, and `libb.seal` calls `libc.mac`.
- `libc.mac` calls `hmac.new(KEY, data, hashlib.sha256)`. This is an HMAC-SHA256 computed with a hardcoded key, at `libc/__init__.py` line 8.

`liba` and `libb` contain no cryptography of their own; they only pass the call along. I read the installed copies in the venv's `site-packages`, and they match the package sources.

I did not claim the `hashlib.sha256` argument separately. It is part of the same call, so I counted it once as HMAC.

```json
{"claims": [{"component": "cbench-depth3-libc", "file": "libc/__init__.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```