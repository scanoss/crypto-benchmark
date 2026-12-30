The inventory lists one cryptographic use in the dependencies, and the application reaches it from its entry point. I didn't read the call chain in the source myself. The reachability comes from the scanner's call chain. My one source check only confirmed that `app/main.py` starts with `import liba`.

- **Reachable:** `libc/__init__.py`, line 8, in `cbench-depth3-libc` 1.0.0. It computes an HMAC-SHA-256 tag with `hmac.new(KEY, data, hashlib.sha256).digest()`. The scanner's call chain is `liba.seal`, then `libb.seal`, then `libc.mac`, then `hmac.HMAC.digest`. The dependency path is `liba`, `libb`, `libc`.
- **Unreachable:** none. The inventory has no other findings in the dependencies.

HMAC-SHA-256 is a symmetric MAC, so it isn't a post-quantum migration concern. The scanner marks its post-quantum status as not applicable.

```json
{"claims": [{"component": "pkg:pypi/cbench-depth3-libc@1.0.0", "file": "libc/__init__.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```