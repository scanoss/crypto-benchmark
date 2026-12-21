Only one cryptographic use exists in the dependencies, and the application reaches it. The call path is `app/main.py` → `liba.seal` → `libb.seal` → `libc.mac`.

- **Entry point:** `main()` calls `run()`, which calls `liba.seal(data)` (`app/main.py`, lines 4–9).
- **`liba`:** `seal` calls `libb.seal` (`liba/liba/__init__.py`, line 5).
- **`libb`:** `seal` calls `libc.mac` (`libb/libb/__init__.py`, line 5).
- **`libc`:** `mac` computes `hmac.new(KEY, data, hashlib.sha256).digest()` (`libc/libc/__init__.py`, line 8). This is an HMAC keyed with SHA-256, and it is reachable.

Nothing is unreachable, because the three libraries contain no other cryptographic calls. The `import hashlib` and `import hmac` lines and the `KEY` constant are not uses. I did not review the files under `venv/` (pip's own code) or the copies under each `build/lib/`. The latter are build artifacts. I read only the `__init__.py` source files.

```json
{"claims": [{"component": "libc", "file": "libc/__init__.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```