The application's entry point never reaches any dependency cryptography. The only use is in `libc`, and no call path from `main()` gets there.

- **Entry point:** `app/main.py` runs `main()`, which only prints "hello".
- **Unused function:** `run(data)` calls `liba.seal(data)`, but nothing calls `run`, and `main()` doesn't either.
- **Dependency chain:** `liba.seal` calls `libb.seal`, which calls `libc.mac`. This chain is never entered from the entry point.
- **The one cryptographic use:** `libc/__init__.py` line 8 computes an HMAC-SHA-256 with a hardcoded key: `hmac.new(KEY, data, hashlib.sha256).digest()`.
- **Other packages:** `liba` and `libb` contain no cryptography of their own. `pip` is installed in the environment, but I did not look inside it.
- **Installed copies:** I read the installed `libc` and `libb` and they match the source. I did not diff `liba` or the wheels.

```json
{"claims": [{"component": "cbench-depth3-libc", "file": "libc/__init__.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```