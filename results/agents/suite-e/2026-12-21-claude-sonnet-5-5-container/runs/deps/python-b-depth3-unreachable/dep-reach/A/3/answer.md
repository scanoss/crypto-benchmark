The dependencies contain one cryptographic use, and the application never reaches it.

- The entry point is `main()` in `app/main.py`. It only prints "hello".
- `run(data)` in `app/main.py` calls `liba.seal`. Nothing calls `run`, and `main()` doesn't either.
- The chain below `run` is `liba.seal`, then `libb.seal`, then `libc.mac`. `libc.mac` is the function that computes the HMAC.
- That use is at line 8 of `libc/__init__.py` in `cbench-depth3-libc`. It calls `hmac.new` with a hard-coded key and SHA-256. The code is the same in the installed copy under `venv/lib/python3.12/site-packages`.
- `liba` and `libb` contain no cryptographic calls of their own. They only pass the data down.

Because no call path runs from `main()` to `libc.mac`, I marked the use "unreachable".

```json
{"claims": [{"component": "cbench-depth3-libc", "file": "libc/__init__.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```