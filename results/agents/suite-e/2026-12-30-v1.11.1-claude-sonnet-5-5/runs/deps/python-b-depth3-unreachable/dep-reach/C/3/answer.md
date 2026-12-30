The dependencies contain one cryptographic use, and the application never reaches it from its entry point.

- **The use:** `libc/__init__.py` line 8, in `mac()`, calls `hmac.new(KEY, data, hashlib.sha256)`. That is HMAC-SHA-256 with a hardcoded key. It belongs to `cbench-depth3-libc`.
- **The dependency chain:** the chain `app.main.run` → `liba.seal` → `libb.seal` → `libc.mac` does lead to that call.
- **Why it is unreachable:** the entry point is `main()`, run under `if __name__ == "__main__"`, and it only prints "hello". Nothing calls `run()`, so the chain never starts. The call is dead code as far as the entry point goes.
- **Quantum exposure:** HMAC-SHA-256 is a symmetric primitive, so it needs no post-quantum migration.

This matches the scanner's verdict of unreachable. I read the same file from the installed copy in `venv/lib/python3.12/site-packages/`. The `libc/build/lib/` and `libc/libc/` copies are build and source duplicates, so I did not report them separately.

```json
{"claims": [{"component": "pkg:pypi/cbench-depth3-libc@1.0.0", "file": "libc/__init__.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```