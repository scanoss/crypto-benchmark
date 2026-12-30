The dependencies contain one cryptographic use, and the application never reaches it from its entry point.

- **The use:** `libc/__init__.py` line 8 calls `hmac.new(KEY, data, hashlib.sha256)`, which computes an HMAC-SHA-256 with a hardcoded key. The installed copy in `venv/lib/python3.12/site-packages/libc` has the same code as the `libc` source.
- **The chain:** `run()` calls `liba.seal`, which calls `libb.seal`, which calls `libc.mac`, which runs the HMAC.
- **Why it is unreachable:** the entry point is `main()` in `app/main.py`. It only prints "hello" and never calls `run()`. Nothing else calls `run()` either. The dependency chain exists, but no call path from `main()` runs it.

I did not report the `hashlib.sha256` reference separately. It is an argument to the same `hmac.new` call, not a second call. I also found no other cryptographic calls in `liba` or `libb`. Their `seal` functions only delegate.

```json
{"claims": [{"component": "cbench-depth3-libc", "file": "libc/__init__.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```