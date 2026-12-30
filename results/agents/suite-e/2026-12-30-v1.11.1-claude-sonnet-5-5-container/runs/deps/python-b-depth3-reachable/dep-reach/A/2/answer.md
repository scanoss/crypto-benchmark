The application's entry point reaches one cryptographic use in its dependencies. I found no other uses in them.

The call path is `app/main.py` `main()` → `run()` → `liba.seal` → `libb.seal` → `libc.mac`. The last function, `libc.mac`, is at `libc/__init__.py:8`. It computes an HMAC with SHA-256 over the input data, using the hardcoded key `cbench-suite-b-key`.

I read the installed copies of `liba`, `libb` and `libc` in the venv's site-packages. `liba` and `libb` only forward the call and contain no cryptography of their own. Nothing in them is unreachable, so the list has no "unreachable" claims.

```json
{"claims": [{"component": "cbench-depth3-libc", "file": "libc/__init__.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```