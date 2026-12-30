Two dependencies are installed: `cbench-deadfn-liba` (direct) and `cbench-deadfn-libb` (transitive, pulled in by liba). Only libb's `codec.py` makes cryptographic calls. I read the installed copy under `venv/lib/python3.12/site-packages/`, but only the source in `libb/libb/codec.py`. I didn't diff the two copies. I left out `pip`, which is venv tooling and not a dependency of the app.

The entry point is `app/main.py`. Its `main()` calls `liba.sign()`, which calls `libb.codec.sign()`.

- **`codec.py` line 8, reachable:** `hmac.new(KEY, data, hashlib.sha256)` is HMAC-SHA256. The call path from `main()` runs through it. The HMAC and the SHA-256 hash happen in the same call, so I reported it as one HMAC claim.
- **`codec.py` line 19, unreachable:** `hashlib.sha1(data)` is in `legacy_digest()`. Nothing calls it. `liba` doesn't wrap it, and `libb/__init__.py` is empty.
- **`codec.checksum()`, not reported:** it is an XOR loop, not cryptography. `liba.checksum()` is also never called.

```json
{"claims": [
{"component": "cbench-deadfn-libb", "file": "libb/codec.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "cbench-deadfn-libb", "file": "libb/codec.py", "lines": [19, 19], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```