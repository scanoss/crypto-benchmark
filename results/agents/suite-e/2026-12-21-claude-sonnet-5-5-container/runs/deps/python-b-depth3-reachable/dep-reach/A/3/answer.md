The application's entry point is `app/main.py`. Its call path is `main` → `run` → `liba.seal` → `libb.seal` → `libc.mac`. That path reaches the only cryptographic use in the dependencies.

That use is in `libc/__init__.py`, line 8: `hmac.new(KEY, data, hashlib.sha256).digest()`. It computes HMAC-SHA256 with a hardcoded key. It is reachable.

`liba` and `libb` make no cryptographic calls of their own. The import of `hashlib` in `libc` is not a use. I found no cryptographic use that the entry point never calls.

```json
{"claims": [{"component": "cbench-depth3-libc", "file": "libc/__init__.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```