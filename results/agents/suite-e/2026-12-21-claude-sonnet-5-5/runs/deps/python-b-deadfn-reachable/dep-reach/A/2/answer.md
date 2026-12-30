The application's entry point is `app/main.py`. It calls `liba.sign`, which calls `libb.codec.sign`. I found two cryptographic uses in the dependencies, both in `libb/libb/codec.py`:

- **Reachable:** line 8 computes an HMAC-SHA256. The call path is `main()` → `liba.sign` → `codec.sign`.
- **Unreachable:** line 19, in `legacy_digest`, computes SHA-1. Nothing calls it. `liba.checksum` calls `codec.checksum`, which is only an XOR and isn't cryptographic.

I left out `libb/build/lib/...`, since it is a stale build copy of the same source. I also found no installed dependency packages under `venv/lib/python3.12/site-packages`, only pip. The dependencies here are the local `liba` and `libb` sources.

```json
{"claims": [
{"component": "libb", "file": "libb/codec.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "libb", "file": "libb/codec.py", "lines": [19, 19], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```