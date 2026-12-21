Neither dependency's cryptography is reachable from the entry point. I only read the source, and I didn't run anything.

The entry point is `app/main.py`. It calls only `liba.checksum`, which calls `libb.codec.checksum`. That function is a plain XOR loop, so it performs no cryptography.

The dependency chain is `cbench-deadfn-liba` (the only entry in `requirements.txt`), which depends on `libb`. All the cryptography is in `libb/libb/codec.py`:

- **Line 8, `sign`:** `hmac.new(KEY, data, hashlib.sha256)` computes an HMAC-SHA-256. The application never calls it. `liba.sign` wraps it, but nothing in `app/main.py` calls `liba.sign`, so it is unreachable.
- **Line 19, `legacy_digest`:** `hashlib.sha1(data)` computes a SHA-1 hash. Nothing in the application or in `liba` calls it, so it is unreachable.

`libb/libb/__init__.py` is empty. The `venv` directory only contains pip, which isn't one of the application's dependencies, so I left it out. I use `libb` as the component name for `libb/libb/codec.py`. I didn't confirm the published package name.

```json
{"claims": [
{"component": "libb", "file": "libb/codec.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "libb", "file": "libb/codec.py", "lines": [19, 19], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```