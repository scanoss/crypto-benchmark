The application's entry point is `main()` in `app/main.py`. It calls `liba.sign`, which calls `libb.codec.sign`. The dependencies are `cbench-deadfn-liba`, which depends on `cbench-deadfn-libb`. I found two cryptographic uses, both in `libb/codec.py`, and no others in the installed dependencies.

- **Reachable:** `codec.py` line 8 computes `hmac.new(KEY, data, hashlib.sha256)`, which is HMAC-SHA-256. The call path is `main` → `liba.sign` → `codec.sign`. This HMAC also uses SHA-256 as its hash. I recorded it as a single HMAC claim and did not add a separate SHA-256 claim.
- **Unreachable:** `codec.py` line 19 computes `hashlib.sha1(data)` inside `legacy_digest`. Nothing calls `legacy_digest`, so no path from the entry point reaches it. This is the SHA-1 use.

`codec.checksum` does no cryptography. It is a plain XOR loop, so I did not list it.

I read `codec.py` in both the source tree (`libb/libb/`) and the installed copy (`venv/lib/python3.12/site-packages/libb/`). The two have the same line numbers.

```json
{"claims": [
{"component": "cbench-deadfn-libb", "file": "libb/codec.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "cbench-deadfn-libb", "file": "libb/codec.py", "lines": [19, 19], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```