The application reaches one cryptographic use in its dependencies, and I found no unreachable ones.

The call path is `app/main.py` `main()` → `run()` → `liba.seal` → `libb.seal` → `libc.mac`. `libc.mac` computes an HMAC with SHA-256 at line 8 of `libc/libc/__init__.py`. The key is hardcoded in that file.

`liba` and `libb` only forward the call and perform no cryptography themselves. The `build/lib` directories hold copies of the same sources, so I did not report them separately. I read only the application and the three local packages (`liba`, `libb`, `libc`). I did not scan the venv's installed packages, which are mostly pip, so any crypto there is not covered.

```json
{"claims": [{"component": "libc", "file": "libc/__init__.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```