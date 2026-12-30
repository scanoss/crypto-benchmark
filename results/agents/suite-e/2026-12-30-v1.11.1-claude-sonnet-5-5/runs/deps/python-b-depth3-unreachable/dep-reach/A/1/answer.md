The only cryptography in the installed dependencies is one HMAC-SHA256 call, and the entry point never reaches it.

- **Entry point:** `app/main.py` runs `main()` under `if __name__ == "__main__"`. `main()` only prints "hello".
- **Call chain:** `run()` calls `liba.seal`, which calls `libb.seal`, which calls `libc.mac`, which does the HMAC. Nothing calls `run()`, so no call path from the entry point reaches that chain.
- **Dependency chain:** `requirements.txt` pins `cbench-depth3-liba`. liba requires libb, and libb imports libc. The libc package is installed in the venv, but liba's metadata doesn't list it as a requirement.
- **The use:** `libc/__init__.py` line 8 calls `hmac.new(KEY, data, hashlib.sha256)`. That is HMAC with SHA-256 and a hard-coded key.
- **No other crypto:** liba and libb contain no crypto calls of their own, and pip's vendored code was out of scope.

I read the installed sources directly. I did not read the wheels in `wheels/`, because Bash was denied. A search of the wheels for crypto names found nothing, which may not mean much since wheels are compressed.

```json
{"claims": [{"component": "cbench-depth3-libc", "file": "libc/__init__.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```