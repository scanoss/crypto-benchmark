The application's entry point is `app/main.py`. Its `main()` calls `liba.sign`, which calls `libb.codec.sign`. That function computes an HMAC-SHA256, so the call is reachable. `libb.codec.legacy_digest` computes SHA-1, and no path from `main()` reaches it. `liba.checksum` only does an XOR and has no cryptography.

I left out the venv's `pip` package because it isn't one of the application's dependencies. I only inspected the `liba` and `libb` sources, not the other packages in the venv. `libb`'s `__init__.py` is empty.

```json
{"claims": [
{"component": "libb", "file": "libb/codec.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "libb", "file": "libb/codec.py", "lines": [8, 8], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"},
{"component": "libb", "file": "libb/codec.py", "lines": [19, 19], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```