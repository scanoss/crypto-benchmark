The application never reaches any dependency cryptography. Its entry point is `app/main.py`, and `main()` only prints "hello". `run(data)` is the only function that calls `liba.seal`, and nothing calls `run`. The chain `liba.seal` → `libb.seal` → `libc.mac` → HMAC-SHA-256 is therefore dead code. The inventory marks every finding unreachable except one marked unknown (`build_tracker.py`). I treated that one as unreachable too. The app never imports `pip`, which is only installed in the venv.

I listed the calls that perform an operation or create an object. I left out constants and configuration values. These are the `ssl.PROTOCOL_*` constants, `PROTOCOL_*` aliases, and `verify_mode`.

- **`cbench-depth3-libc`:** `libc/__init__.py` line 8 computes HMAC-SHA-256 and is unreachable.
- **`pip` 24.0 hashes:** SHA-224, SHA-256, SHA-1, SHA-512, MD5 and generic `hashlib.new` calls are all unreachable.
- **`pip` TLS and certificates:** `ssl` contexts, certificate loading, `wrap_socket`, `truststore`, and pyOpenSSL and `cryptography` certificate calls are all unreachable.
- **`pip` random bytes:** the `os.urandom` calls are unreachable.

```json
{"claims": [
{"component": "pkg:pypi/cbench-depth3-libc@1.0.0", "file": "libc/__init__.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:pypi/pip@24.0", "file": "pip/_internal/cache.py", "lines": [29, 29], "algorithm": "SHA-224", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:pypi/pip@24.0", "file": "pip/_internal/cli/req_command.py", "lines": [65, 65], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:pypi/pip@24.0", "file": "pip/_internal/commands/hash.py", "lines": [56, 56], "algorithm": "unknown", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:pypi/pip@24.0", "file": "pip/_internal/operations/build/build_tracker.py", "lines": [85, 85], "algorithm": "SHA-224", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:pypi/pip@24.0", "file": "pip/_internal/self_outdated_check.py", "lines": [38, 38], "algorithm": "SHA-224", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:pypi/pip@24.0", "file": "pip/_internal/utils/hashes.py", "lines": [80, 80], "algorithm": "unknown", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:pypi/pip@24.0", "file": "pip/_internal/utils/misc.py", "lines": [662, 662], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:pypi/pip@24.0", "file": "pip/_vendor/cachecontrol/caches/file_cache.py", "lines": [95, 95], "algorithm": "SHA-224", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:pypi/pip@24.0", "file": "pip/_vendor/distlib/database.py", "lines": [1032, 1032], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:pypi/pip@24.0", "file": "pip/_vendor/distlib/index.py", "lines": [269, 269], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:pypi/pip@24.0", "file": "pip/_vendor/distlib/index.py", "lines": [270, 270], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:pypi/pip@24.0", "file": "pip/_vendor/distlib/util.py", "lines": [1496, 1496], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:pypi/pip@24.0", "file": "pip/_vendor/distlib/util.py", "lines": [1500, 1500], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "pkg:pypi/pip@24.0", "file": "pip/_vendor/distlib/util.py", "lines": [1504, 1504], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "pkg:pypi/pip@24.0", "file": "pip/_vendor/distlib/util.py", "lines": [1508, 1508], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:pypi/pip@24.0", "file": "pip/_vendor/requests/auth.py", "lines": [148, 148], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:pypi/pip@24.0", "file": "pip/_vendor/requests/auth.py", "lines": [156, 156], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:pypi/pip@24.0", "file": "pip/_vendor/requests/auth.py", "lines": [164, 164], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:pypi/pip@24.0", "file": "pip/_vendor/requests/auth.py", "lines": [172, 172], "algorithm": "SHA-512", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:pypi/pip@24.0", "file": "pip/_vendor/requests/auth.py", "lines": [203, 203], "algorithm": "unknown", "what": "other", "verdict": "unreachable"},
{"component": "pkg:pypi/pip@24.0", "file": "pip/_vendor/requests/auth.py", "lines": [205, 205], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:pypi/pip@24.0", "file": "pip/_vendor/urllib3/contrib/_securetransport/low_level.py", "lines": [229, 229], "algorithm": "unknown", "what": "other", "verdict": "unreachable"},
{"component": "pkg:pypi/pip@24.0", "file": "pip/_vendor/urllib3/contrib/pyopenssl.py", "lines": [172, 172], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "pkg:pypi/pip@24.0", "file": "pip/_vendor/urllib3/contrib/pyopenssl.py", "lines": [231, 231], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "pkg:pypi/pip@24.0", "file": "pip/_vendor/urllib3/contrib/pyopenssl.py", "lines": [232, 232], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "pkg:pypi/pip@24.0", "file": "pip/_vendor/urllib3/contrib/pyopenssl.py", "lines": [391, 391], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "pkg:pypi/pip@24.0", "file": "pip/_vendor/urllib3/contrib/pyopenssl.py", "lines": [432, 432], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:pypi/pip@24.0", "file": "pip/_vendor/urllib3/filepost.py", "lines": [19, 19], "algorithm": "unknown", "what": "other", "verdict": "unreachable"},
{"component": "pkg:pypi/pip@24.0", "file": "pip/_vendor/urllib3/util/ssl_.py", "lines": [179, 179], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"}
]}
```