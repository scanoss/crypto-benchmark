The dependencies contain one cryptographic use, and the application never reaches it from its entry point.

- **The use:** `libc/__init__.py` line 8 calls `hmac.new(KEY, data, hashlib.sha256).digest()`. That is HMAC-SHA256 with a hardcoded key. The `libc` package (`cbench-depth3-libc`) is a transitive dependency.
- **The call chain:** `app/main.py` defines `run()`, which calls `liba.seal()`. That calls `libb.seal()`, which calls `libc.mac()`, which runs the HMAC.
- **Why it is unreachable:** the entry point is `main()`, and it only prints "hello". Nothing calls `run()`, so no call path from the entry point reaches the HMAC. The recorded output in `run.txt` is just `hello`.
- **Other packages:** `liba` and `libb` have no cryptographic calls of their own. They only pass data down the chain.

I read the sources of all three libraries. For the installed copy in `venv`, I only searched for `hmac` and `hashlib`, which matched in `libc` alone. That search found no other cryptographic use.

```json
{"claims": [{"component": "cbench-depth3-libc", "file": "libc/__init__.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```