The application never reaches any of the cryptography in its dependencies. The scanner found two uses, both in `libb/codec.py` (package `cbench-deadfn-libb`), and I read the source to confirm that neither is called from the entry point.

The entry point is `app/main.py`. Its `main()` calls `liba.checksum`, which calls `codec.checksum` in `libb`. That function is a plain XOR loop over the bytes and does no cryptography.

- **HMAC-SHA-256, `libb/codec.py` line 8:** this is `hmac.new(KEY, data, hashlib.sha256)` inside `codec.sign`. `liba.sign` calls it, but nothing in the application calls `liba.sign`, so it is unreachable.
- **SHA-1, `libb/codec.py` line 19:** this is `hashlib.sha1(data)` inside `codec.legacy_digest`. Nothing calls that function, so it is unreachable.

```json
{"claims": [
{"component": "pkg:pypi/cbench-deadfn-libb@1.0.0", "file": "libb/codec.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:pypi/cbench-deadfn-libb@1.0.0", "file": "libb/codec.py", "lines": [19, 19], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```