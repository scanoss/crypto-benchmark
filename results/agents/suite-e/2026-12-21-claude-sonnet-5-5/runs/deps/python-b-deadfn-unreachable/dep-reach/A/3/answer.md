Neither of the two cryptographic uses in the dependencies is reachable from the entry point. I read the source in the project directory. I didn't check the installed copies in `venv`, because the glob I tried there returned nothing.

The call path from the entry point is:
- `app/main.py:main()` calls `liba.checksum(b"hello")`.
- `liba.checksum` calls `libb.codec.checksum`.
- `libb.codec.checksum` is a plain XOR loop. It makes no cryptographic call.

The two uses are in `libb/codec.py`, in the `libb` package, which `liba` depends on:
- **Lines 8, `hmac.new(KEY, data, hashlib.sha256)`, HMAC-SHA-256:** unreachable. It sits in `codec.sign`, which only `liba.sign` calls, and nothing in `app/main.py` calls `liba.sign`.
- **Line 19, `hashlib.sha1(data)`, SHA-1:** unreachable. It sits in `codec.legacy_digest`, which nothing calls.

I counted the HMAC call as one use and didn't add a separate claim for the `hashlib.sha256` argument inside it.

```json
{"claims": [
{"component": "libb", "file": "libb/codec.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "libb", "file": "libb/codec.py", "lines": [19, 19], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```