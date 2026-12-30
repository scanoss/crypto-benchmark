The inventory shows no cryptographic use in a dependency that the entry point reaches. The scanner marks 48 of the 49 findings unreachable. The remaining one, `build_tracker.py:85`, has reachability "unknown", with no call chain to check. I left its verdict empty rather than guess.

Some findings are not uses under your definition. They are protocol constants, such as `ssl.PROTOCOL_TLSv1`, `PROTOCOL_SSLv3` and `PROTOCOL_TLS`, and a `verify_mode` assignment. They are `urllib3` `ssl_.py` 65–77, 239 and 287–288, `urllib3` `pyopenssl.py` 99–109, `urllib3` `securetransport.py` 163–183, and `distlib` `util.py` 1503. I left them out.

**cbench-deadfn-libb 1.0.0** (reached through `cbench-deadfn-liba`; unreachable)
- `libb/codec.py:8`: HMAC-SHA-256.
- `libb/codec.py:19`: SHA-1.

**pip 24.0, unreachable**
- **Hashes (SHA-224):**
  - `pip/_internal/cache.py:29`
  - `pip/_internal/self_outdated_check.py:38`
  - `pip/_vendor/cachecontrol/caches/file_cache.py:95`
- **Hashes (other):**
  - `pip/_internal/utils/misc.py:662`: SHA-256.
  - `pip/_vendor/distlib/database.py:1032`: MD5.
  - `pip/_vendor/distlib/index.py:269`: MD5.
  - `pip/_vendor/distlib/index.py:270`: SHA-256.
  - `pip/_vendor/requests/auth.py:148`: MD5.
  - `pip/_vendor/requests/auth.py:156`: SHA-1.
  - `pip/_vendor/requests/auth.py:164`: SHA-256.
  - `pip/_vendor/requests/auth.py:172`: SHA-512.
  - `pip/_vendor/requests/auth.py:205`: SHA-1.
- **Hashes (algorithm chosen at run time):**
  - `pip/_internal/commands/hash.py:56`
  - `pip/_internal/utils/hashes.py:80`
- **Random bytes (`os.urandom`):**
  - `pip/_vendor/requests/auth.py:203`
  - `pip/_vendor/urllib3/contrib/_securetransport/low_level.py:229`
  - `pip/_vendor/urllib3/filepost.py:19`
- **TLS contexts and sockets:**
  - `pip/_internal/cli/req_command.py:65`
  - `pip/_vendor/distlib/util.py:1496`
  - `pip/_vendor/distlib/util.py:1508`
  - `pip/_vendor/urllib3/contrib/pyopenssl.py:432`
  - `pip/_vendor/urllib3/util/ssl_.py:179`
- **Certificates:**
  - `pip/_vendor/distlib/util.py:1500`
  - `pip/_vendor/distlib/util.py:1504`
  - `pip/_vendor/urllib3/contrib/pyopenssl.py:172`
  - `pip/_vendor/urllib3/contrib/pyopenssl.py:231`
  - `pip/_vendor/urllib3/contrib/pyopenssl.py:232`
  - `pip/_vendor/urllib3/contrib/pyopenssl.py:391`

**pip 24.0, reachability unknown**
- `pip/_internal/operations/build/build_tracker.py:85`: SHA-224.

```json
{"claims": [
{"component": "pkg:pypi/cbench-deadfn-libb@1.0.0", "file": "libb/codec.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:pypi/cbench-deadfn-libb@1.0.0", "file": "libb/codec.py", "lines": [19, 19], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:pypi/pip@24.0", "file": "pip/_internal/cache.py", "lines": [29, 29], "algorithm": "SHA-224", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:pypi/pip@24.0", "file": "pip/_internal/cli/req_command.py", "lines": [65, 65], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:pypi/pip@24.0", "file": "pip/_internal/commands/hash.py", "lines": [56, 56], "algorithm": "unknown", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:pypi/pip@24.0", "file": "pip/_internal/operations/build/build_tracker.py", "lines": [85, 85], "algorithm": "SHA-224", "what": "hash", "verdict": ""},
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
{"component": "pkg:pypi/pip@24.0", "file": "pip/_vendor/requests/auth.py", "lines": [203, 203], "algorithm": "CSPRNG", "what": "other", "verdict": "unreachable"},
{"component": "pkg:pypi/pip@24.0", "file": "pip/_vendor/requests/auth.py", "lines": [205, 205], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:pypi/pip@24.0", "file": "pip/_vendor/urllib3/contrib/_securetransport/low_level.py", "lines": [229, 229], "algorithm": "CSPRNG", "what": "other", "verdict": "unreachable"},
{"component": "pkg:pypi/pip@24.0", "file": "pip/_vendor/urllib3/contrib/pyopenssl.py", "lines": [172, 172], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "pkg:pypi/pip@24.0", "file": "pip/_vendor/urllib3/contrib/pyopenssl.py", "lines": [231, 231], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "pkg:pypi/pip@24.0", "file": "pip/_vendor/urllib3/contrib/pyopenssl.py", "lines": [232, 232], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "pkg:pypi/pip@24.0", "file": "pip/_vendor/urllib3/contrib/pyopenssl.py", "lines": [391, 391], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "pkg:pypi/pip@24.0", "file": "pip/_vendor/urllib3/contrib/pyopenssl.py", "lines": [432, 432], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:pypi/pip@24.0", "file": "pip/_vendor/urllib3/filepost.py", "lines": [19, 19], "algorithm": "CSPRNG", "what": "other", "verdict": "unreachable"},
{"component": "pkg:pypi/pip@24.0", "file": "pip/_vendor/urllib3/util/ssl_.py", "lines": [179, 179], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"}
]}
```