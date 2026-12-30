The dependencies contain one cryptographic use, and the application never reaches it from its entry point.

- **The use:** `libc/__init__.py` line 8 computes an HMAC-SHA-256 tag with `hmac.new(KEY, data, hashlib.sha256).digest()`. It sits in `libc`, which is `cbench-depth3-libc`. The chain of dependencies is `liba`, then `libb`, then `libc`.
- **Why it is unreachable:** `app/main.py` has a `run()` function that calls `liba.seal`, and `liba.seal` calls `libb.seal`, which calls `libc.mac`, which holds the HMAC. So a call path exists from `run()` to the HMAC. But the entry point is `main()`, under `if __name__ == "__main__"`. It only prints "hello" and never calls `run()`. No call path from the entry point reaches the HMAC, which agrees with the scanner's "unreachable".

The HMAC-SHA-256 call is symmetric and is not a post-quantum migration concern. Nothing else in the dependencies is cryptographic.

```json
{"claims": [{"component": "pkg:pypi/cbench-depth3-libc@1.0.0", "file": "libc/__init__.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```