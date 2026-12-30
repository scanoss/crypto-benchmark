The dependencies contain one cryptographic use, and the application's entry point never reaches it.

- **Entry point:** `app/main.py` runs `main()`, which only prints "hello". The function `run()` calls `liba.seal`, but nothing calls `run()`.
- **Dependency chain:** `liba.seal` calls `libb.seal`, which calls `libc.mac`. In the installed `libc` package, `mac` computes an HMAC-SHA256 at line 8 of `libc/__init__.py`.
- **Result:** No call path from the entry point reaches `libc.mac`, so I marked it unreachable.
- **Other packages:** `liba` and `libb` contain no cryptographic calls. `pip` is installed in the environment, but I didn't inspect it and it isn't part of the application's requirements.
- **Not checked:** I read `libc` in the virtual environment. I read `liba` and `libb` only in their source directories, not in the virtual environment. I couldn't read the run log (`run.txt`) because the shell command was denied.

```json
{"claims": [{"component": "cbench-depth3-libc", "file": "libc/__init__.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```