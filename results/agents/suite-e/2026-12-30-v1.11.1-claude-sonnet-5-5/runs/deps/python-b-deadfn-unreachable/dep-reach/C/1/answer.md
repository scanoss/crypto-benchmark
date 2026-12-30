The application's only call into a dependency is `liba.checksum`, and that reaches no cryptography. `app/main.py` calls `liba.checksum(b"hello")`, which calls `libb.codec.checksum`. That function is a plain XOR loop.

The two cryptographic uses are both in `libb/codec.py`, in the `cbench-deadfn-libb` package. It comes in through `cbench-deadfn-liba`. I read the source for both files and the inventory flags both uses as unreachable.

- **Lines 8–8, HMAC-SHA-256:** `sign()` calls `hmac.new(KEY, data, hashlib.sha256)`. `liba.sign` wraps it, but nothing calls either one, so it is unreachable.
- **Lines 19–19, SHA-1:** `legacy_digest()` calls `hashlib.sha1(data)`. Nothing calls it, so it is unreachable.

No dependency cryptography is reachable. I read only the application's entry file and `libb/libb/codec.py`, plus the inventory and a grep of the `.py` files. The grep also matched the installed copies under `venv/` and `build/`, but I did not read those. The installed copy in `venv/` has the same function layout as the source.

```json
{"claims": [
{"component": "pkg:pypi/cbench-deadfn-libb@1.0.0", "file": "libb/codec.py", "lines": [8, 8], "algorithm": "HMAC-SHA-256", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:pypi/cbench-deadfn-libb@1.0.0", "file": "libb/codec.py", "lines": [19, 19], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```