Nothing in any dependency is reachable from the application's entry point. I read `app/main.py` and the three local libraries, and the scanner marks every finding unreachable except one it leaves "unknown".

**Why nothing is reachable**
- `app/main.py` has one entry point, `main()`, and it only prints "hello".
- `run()` calls `liba.seal()`, but nothing calls `run()`.
- The chain `liba.seal`, then `libb.seal`, then `libc.mac` ends in the HMAC-SHA-256 call at `libc/__init__.py:8`. No path from `main()` reaches it.
- The application never imports `pip`. The scanner also gives every `pip` finding an unreachable verdict, except `build_tracker.py:85`, which it leaves "unknown". I found no path from `main()` to that line either, so I report it as unreachable.

**What I left out**
- I did not list lines that only set a constant or a configuration value. These are the `ssl.PROTOCOL_*` mappings in `pyopenssl.py`, `securetransport.py` and `urllib3/util/ssl_.py`, plus `verify_mode` in `distlib/util.py`. They are not calls.
- I listed `hashlib.new` in `pip/_internal/commands/hash.py` and `pip/_internal/utils/hashes.py` with algorithm "unknown", because the algorithm is chosen at run time.
- I listed the two PyOpenSSL certificate dumps and the `x509` certificate load at `pyopenssl.py:231` and `pyopenssl.py:232` as certificate uses.

**All dependency uses (all unreachable)**
- **`cbench-depth3-libc`:** HMAC-SHA-256 at `libc/__init__.py:8`.
- **`pip` hashes:**
  - SHA-224 in `cache.py`, `build_tracker.py`, `self_outdated_check.py` and `cachecontrol/file_cache.py`.
  - SHA-256 in `misc.py`, `distlib/index.py` and `requests/auth.py`.
  - MD5 in `distlib/database.py`, `distlib/index.py` and `requests/auth.py`.
  - SHA-1 and SHA-512 in `requests/auth.py`.
- **`pip` randomness:** `os.urandom` in `requests/auth.py`, `securetransport/low_level.py` and `urllib3/filepost.py`.
- **`pip` TLS and certificates:** `truststore.SSLContext`, the `ssl` context and socket wrapping in `distlib/util.py`, `ssl.wrap_socket` in `urllib3/util/ssl_.py`, and the PyOpenSSL context and certificate calls in `pyopenssl.py`.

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