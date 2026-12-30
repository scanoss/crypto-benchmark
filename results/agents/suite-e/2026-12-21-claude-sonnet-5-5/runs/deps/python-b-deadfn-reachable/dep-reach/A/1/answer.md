The application's entry point is `app/main.py`. It calls `liba.sign`, which calls `libb.codec.sign`, so the chain is `main.py` → `liba/__init__.py` → `libb/codec.py`. The packages `liba` and `libb` are in the project tree, not in the venv's site-packages. I read their source there. I did not audit the venv's `pip`, because it isn't a dependency in `requirements.txt`.

`libb/codec.py` has two cryptographic uses:
- **Line 8, HMAC-SHA256:** `hmac.new(KEY, data, hashlib.sha256)` in `sign`. This is reachable.
- **Line 19, SHA-1:** `hashlib.sha1(data)` in `legacy_digest`. Nothing calls it, so it is unreachable.

`liba.checksum` and `codec.checksum` are not reachable either, but `checksum` is just an XOR loop with no cryptography. The `build/lib` copies are duplicates of the same packages, so I did not report them separately. I did not read them.

```json
{"claims": [
{"component": "libb", "file": "libb/codec.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "libb", "file": "libb/codec.py", "lines": [19, 19], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```