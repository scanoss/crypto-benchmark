The application's entry point is `main()` in `app/main.py`. It calls `liba.checksum`, which calls `libb.codec.checksum`. That function is a plain XOR loop and uses no cryptography.

`libb/libb/codec.py` has two cryptographic uses, and neither is on a call path from `main()`:
- **Line 8:** `hmac.new(KEY, data, hashlib.sha256)` is an HMAC-SHA256. It sits in `codec.sign`, which `liba.sign` wraps. Nothing calls `liba.sign`, so this use is unreachable.
- **Line 19:** `hashlib.sha1(data)` is a SHA-1 hash in `legacy_digest`. Nothing calls that function, so this use is unreachable.

`liba` has no cryptographic calls of its own. I read `codec.py` from the project's source tree under `libb/libb/`, not the installed copy in the venv.

```json
{"claims": [
{"component": "cbench-deadfn-libb", "file": "libb/codec.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "cbench-deadfn-libb", "file": "libb/codec.py", "lines": [19, 19], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```