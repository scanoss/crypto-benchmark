Only one of the two dependencies contains cryptography the application reaches, and that is none: the entry point never gets to any of it.

The entry point is `app/main.py`. It calls only `liba.checksum`, which calls `libb.codec.checksum`. That function is a plain XOR loop and does no cryptography.

`libb/codec.py` has two cryptographic uses, and no call path from `main` reaches either:
- **Line 8:** `hmac.new(KEY, data, hashlib.sha256)` in `sign`. It is HMAC-SHA-256. `liba.sign` wraps it, but nothing calls `liba.sign`.
- **Line 19:** `hashlib.sha1(data)` in `legacy_digest`. Nothing calls it at all.

`liba` has no cryptography of its own. I read the sources under `<workdir>/liba` and `<workdir>/libb`. I did not diff them against the copies installed in the venv.

```json
{"claims": [
{"component": "cbench-deadfn-libb", "file": "libb/codec.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "cbench-deadfn-libb", "file": "libb/codec.py", "lines": [19, 19], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```