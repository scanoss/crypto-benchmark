The dependencies contain one cryptographic use, and the application never reaches it.

- **Entry point:** `app/main.py` runs `main()`, which only prints "hello".
- **Unused path:** `run(data)` in `main.py` calls `liba.seal`, which calls `libb.seal`, which calls `libc.mac`. Nothing calls `run()`, so that chain never runs.
- **The use:** `libc/__init__.py`, line 8, calls `hmac.new(KEY, data, hashlib.sha256)`. That is an HMAC-SHA-256 with a hard-coded key. The installed copy in the venv matches the source. I read the code and did not run it.
- **Other dependencies:** `liba` and `libb` only forward the call and have no cryptography of their own.

```json
{"claims": [{"component": "cbench-depth3-libc", "file": "libc/__init__.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```