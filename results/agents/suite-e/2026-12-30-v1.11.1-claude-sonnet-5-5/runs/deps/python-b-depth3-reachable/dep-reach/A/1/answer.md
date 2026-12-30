The application's entry point reaches one cryptographic use in its dependencies, and no dependency crypto is unreachable.

The call path is `app/main.py` `main()` → `run()` → `liba.seal` → `libb.seal` → `libc.mac`. `libc.mac` computes an HMAC with SHA-256 at line 8 of `libc/__init__.py`. That is the only crypto call in `liba`, `libb` and `libc`.

I searched only the three libraries' own source for `hmac.new` and `hashlib.` calls. I didn't scan the venv's `pip` package, which is installed there, and I didn't check the installed copies in `site-packages` against the source. The `build/lib` copy of `libc` has the same call, but it's a build artifact and not what the venv installs, so I left it out. I used the source path `libc/libc/__init__.py` because Bash was denied and I couldn't confirm the installed file. The installed copy is `venv/lib/python3.12/site-packages/libc/__init__.py`.

```json
{"claims": [{"component": "libc", "file": "libc/__init__.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```