Two cryptographic uses sit inside the dependencies. The application reaches one of them and never calls the other.

The entry point is `app/main.py`. It calls `liba.sign(...)`, which calls `libb.codec.sign(...)`. I did not run anything. This comes from reading the source of the dependencies `liba` and `libb`, which sit in the project directory. The venv only showed pip in my listing, and I left pip out as unrelated to the application's call path.

- **Reachable:** `libb/libb/codec.py` line 8 computes `hmac.new(KEY, data, hashlib.sha256)`, an HMAC-SHA256. I counted it as one use, because the `hashlib.sha256` there is only the digest argument to the HMAC.
- **Unreachable:** `libb/libb/codec.py` line 19, in `legacy_digest`, computes `hashlib.sha1(data)`. Nothing calls it. `liba.checksum` calls `codec.checksum`, which is a plain XOR and not cryptographic.

```json
{"claims": [
{"component": "libb", "file": "libb/codec.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "libb", "file": "libb/codec.py", "lines": [19, 19], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```