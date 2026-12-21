Two cryptographic uses sit inside the dependencies, and the application reaches neither.

The entry point is `app/main.py`. Its `main()` calls only `liba.checksum`, which calls `libb.codec.checksum`. That function is a plain XOR loop, so it performs no cryptography.

In `libb/libb/codec.py`:
- **Line 8, `sign`:** this computes HMAC-SHA256 with `hmac.new(KEY, data, hashlib.sha256)`. `liba.sign` wraps it, but nothing in `main()` calls either function, so it is unreachable.
- **Line 19, `legacy_digest`:** this computes `hashlib.sha1(data)`. Nothing calls it, so it is unreachable.

I found no other dependency source that makes cryptographic calls. `libb/libb/__init__.py` is empty. `liba` has no cryptographic calls of its own. I didn't search the files under `venv/`, which is pip's own code, and I didn't read the `build/lib` copies.

I couldn't use Bash in this session, so this comes from reading the files directly.

```json
{"claims": [
{"component": "libb", "file": "libb/codec.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "libb", "file": "libb/codec.py", "lines": [19, 19], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```