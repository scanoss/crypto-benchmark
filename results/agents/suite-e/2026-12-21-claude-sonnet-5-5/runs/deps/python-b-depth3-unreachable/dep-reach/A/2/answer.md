The application's entry point, `main()` in `app/main.py`, only prints "hello". The only cryptography in the dependencies is in `libc`. It is reached through the chain `run()` → `liba.seal` → `libb.seal` → `libc.mac`, but nothing in `main()` calls `run()`. So no call path from the entry point reaches it, and I mark it unreachable.

`libc/__init__.py` line 8 computes an HMAC with SHA-256 as the digest. That one call is both an HMAC and a SHA-256 use, so I report it as a single claim, labelled HMAC. `liba` and `libb` contain no cryptographic calls of their own.

I did not check the vendored code inside `pip` for cryptographic calls. I read the installed copies of the three libraries only through their source files, and I could not run any commands here.

```json
{"claims": [{"component": "cbench-depth3-libc", "file": "libc/__init__.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```