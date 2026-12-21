I'm going with the inventory's call chains. Bash was denied, so I couldn't open the source files to check them myself.

**Reachable.** Only one use is reachable. The call chain is `main.main` → `liba.sign` → `libb.codec.sign`, and it ends in `hmac.new(KEY, data, hashlib.sha256).digest()` at `libb/codec.py` line 8. That is HMAC-SHA-256.

**Unreachable.** Every other use has no call path from the entry point:
- `libb/codec.py` line 19 calls SHA-1 and is dead code.
- The pip 24.0 uses are all unreachable. They are hashlib digests (MD5, SHA-1, SHA-224, SHA-256, SHA-512), `os.urandom`, and TLS and certificate calls through `ssl`, truststore and pyOpenSSL.

**Unknown, reported as unreachable.** The SHA-224 call at `pip/_internal/operations/build/build_tracker.py` line 85 has reachability "unknown". No call path was shown for it, so I put it with the unreachable ones.

**Left out.** I left out the inventory entries that are not calls: `ssl.PROTOCOL_*` constants, `verify_mode` assignments, and the `PROTOCOL_TLS` aliases in `urllib3/util/ssl_.py`. By your definition these are constants or configuration values, not uses.

```json
{"claims": [
{"component": "pkg:pypi/cbench-deadfn-libb@1.0.0", "file": "libb/codec.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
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