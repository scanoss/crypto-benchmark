The application's entry point is `app/main.py`. Its `main()` calls `liba.sign`, and that calls `libb.codec.sign`. Both packages are installed in the venv, and `libb` is a transitive dependency.

- **Reachable:** `libb/codec.py` line 8 computes `hmac.new(KEY, data, hashlib.sha256)`. This is HMAC-SHA256, and the call path from `main()` runs it.
- **Unreachable:** `libb/codec.py` line 19 computes `hashlib.sha1(data)` inside `legacy_digest`. Nothing calls that function, including `liba`, so no path from the entry point reaches it.

`liba.checksum` and `codec.checksum` are not cryptographic. They only XOR the bytes together.

```json
{"claims": [
{"component": "cbench-deadfn-libb", "file": "libb/codec.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "cbench-deadfn-libb", "file": "libb/codec.py", "lines": [19, 19], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```