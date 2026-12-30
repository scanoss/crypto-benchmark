Two dependency calls are cryptographic. The application's entry point reaches one of them and never reaches the other.

The call path starts at `app/main.py`. `main()` calls `liba.sign`, which calls `libb.codec.sign`.

- **Reachable:** `libb/codec.py` line 8 computes an HMAC-SHA-256 with `hmac.new(KEY, data, hashlib.sha256)`. This is the only cryptography the entry point reaches.
- **Unreachable:** `libb/codec.py` line 19 computes SHA-1 with `hashlib.sha1(data)` in `legacy_digest`. Nothing in the application or in `liba` calls `legacy_digest`.

`liba.checksum` and `codec.checksum` are not cryptographic. The checksum is a plain XOR loop.

I read the sources in `liba/` and `libb/`, not the installed copies under `venv`, and I did not diff the two. The line numbers are for `libb/libb/codec.py`.

```json
{"claims": [
{"component": "cbench-deadfn-libb", "file": "libb/codec.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "cbench-deadfn-libb", "file": "libb/codec.py", "lines": [19, 19], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```