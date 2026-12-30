Nothing in the dependencies is reached from the entry point. All the cryptographic uses I found are unreachable.

**Entry point.** `app/main.py` calls `liba.checksum(b"hello")`. That calls `libb.codec.checksum`, which is a plain XOR loop with no cryptography.

**Dependencies with crypto.**
- `cbench-deadfn-libb` has two uses in `libb/codec.py`. Both are unreachable.
  - Line 8 is an HMAC-SHA-256 call in `sign`. Only `liba.sign` calls it, and nothing calls `liba.sign`.
  - Line 19 is a SHA-1 call in `legacy_digest`. Nothing calls it.
- `pip 24.0` is installed in the venv, but the application never imports it. All its uses are unreachable. The scanner marked one of them (`build_tracker.py`, line 85) as "unknown", and I report it as unreachable for the same reason.

The scanner also listed constants and mappings such as `ssl.PROTOCOL_*`, `verify_mode` and `PROTOCOL_TLS_CLIENT`. These are not calls, so I left them out. I did not open the pip files to check each call, so the claims for them rest on the scanner's findings and on the fact that the app never imports pip.

```json
{"claims": [
{"component": "pkg:pypi/cbench-deadfn-libb@1.0.0", "file": "libb/codec.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:pypi/cbench-deadfn-libb@1.0.0", "file": "libb/codec.py", "lines": [19, 19], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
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