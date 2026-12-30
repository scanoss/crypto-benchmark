Neither of the two cryptographic uses in the dependencies is reachable from the application's entry point. Both are in `libb/codec.py`, in the package `cbench-deadfn-libb` 1.0.0. That package comes in through `cbench-deadfn-liba`. I read the source to confirm the inventory's "unreachable" result.

- **Entry point:** `app/main.py` calls only `liba.checksum(b"hello")`. That calls `libb.codec.checksum`, which is a plain XOR loop with no cryptography.
- **`sign`, line 8:** this is HMAC-SHA-256 (`hmac.new(KEY, data, hashlib.sha256)`). `liba.sign` wraps it, but nothing in the application calls `liba.sign`. It is unreachable.
- **`legacy_digest`, line 19:** this is SHA-1 (`hashlib.sha1(data)`). Nothing calls it, not even `liba`. It is unreachable.

I checked only the application's own entry point and the `liba` and `libb` sources. The inventory lists no other cryptographic uses in dependencies.

```json
{"claims": [
{"component": "pkg:pypi/cbench-deadfn-libb@1.0.0", "file": "libb/codec.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:pypi/cbench-deadfn-libb@1.0.0", "file": "libb/codec.py", "lines": [19, 19], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```