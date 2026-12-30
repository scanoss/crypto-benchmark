The inventory lists one cryptographic use in the dependencies, and the application reaches it from its entry point. It is an HMAC-SHA-256 tag in `libc/__init__.py` at line 8, in `cbench-depth3-libc` 1.0.0. The call is `hmac.new(KEY, data, hashlib.sha256).digest()`.

The call chain is `liba.seal`, then `libb.seal`, then `libc.mac`, then `hmac.HMAC.digest`. `cbench-depth3-libc` is a transitive dependency. It comes in through `cbench-depth3-liba` and `cbench-depth3-libb`.

The inventory shows no unreachable cryptography. HMAC-SHA-256 is a symmetric primitive, so the scanner marks its post-quantum status as not applicable. I did not read the source files themselves, so this rests on the scanner's output.

```json
{"claims": [{"component": "pkg:pypi/cbench-depth3-libc@1.0.0", "file": "libc/__init__.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```