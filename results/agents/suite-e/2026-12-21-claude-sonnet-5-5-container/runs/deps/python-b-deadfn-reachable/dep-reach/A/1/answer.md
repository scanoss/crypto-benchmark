The application's entry point, `app/main.py`, calls `liba.sign(b"hello")`. That calls `libb.codec.sign`, which computes an HMAC with SHA-256. Both `liba` and `libb` are installed in the venv. I read `libb`'s `codec.py` there and it matches the project's `libb` source.

**Reachable**
- `libb/codec.py`, line 8: `hmac.new(KEY, data, hashlib.sha256)` is an HMAC-SHA-256. It is reached through `main` → `liba.sign` → `codec.sign`. I counted this as one HMAC use, not a separate hash use for the SHA-256 inside it.

**Unreachable**
- `libb/codec.py`, line 19: `hashlib.sha1(data)` in `legacy_digest`. Nothing calls this function. `liba.checksum` calls `codec.checksum`, which is an XOR loop and not cryptography, and the entry point doesn't call `liba.checksum` anyway.

`liba` has no cryptographic calls of its own.

```json
{"claims": [
{"component": "cbench-deadfn-libb", "file": "libb/codec.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "cbench-deadfn-libb", "file": "libb/codec.py", "lines": [19, 19], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```