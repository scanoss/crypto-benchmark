The application has one cryptographic use in its dependencies, and its entry point reaches it.

The call path is `app/main.py` `main()` → `run()` → `liba.seal` → `libb.seal` → `libc.mac`. `libc.mac` computes an HMAC-SHA256 with a hardcoded key, at `libc/__init__.py` line 8.

`liba` and `libb` only pass the data along and make no cryptographic calls. `import hashlib` and `import hmac` in `libc` are imports, so they aren't uses. I found no unreachable cryptography. The installed copies of the three packages in the virtualenv's `site-packages` match their source directories.

```json
{"claims": [{"component": "cbench-depth3-libc", "file": "libc/__init__.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```