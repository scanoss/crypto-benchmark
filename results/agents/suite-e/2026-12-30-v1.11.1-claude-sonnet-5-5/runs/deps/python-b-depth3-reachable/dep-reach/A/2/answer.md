The application's entry point reaches the only cryptographic use in its dependencies. `main()` calls `run()`, which calls `liba.seal`, then `libb.seal`, then `libc.mac`. That function computes an HMAC with SHA-256, and the key is hardcoded as `b"cbench-suite-b-key"`.

- **Reachable:** `hmac.new(KEY, data, hashlib.sha256)` in `libc/__init__.py`, line 8. The `hashlib.sha256` argument only names the digest. It isn't a separate hash call, so I report one claim.
- **Unreachable:** none. `liba` and `libb` only forward calls and contain no cryptography of their own.

I read only the three dependency packages (`liba`, `libb`, `libc`) and left out `pip`, which is in the virtualenv but isn't an application dependency. The Bash tool was denied in this session, so I read the files directly.

```json
{"claims": [{"component": "cbench-depth3-libc", "file": "libc/__init__.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```