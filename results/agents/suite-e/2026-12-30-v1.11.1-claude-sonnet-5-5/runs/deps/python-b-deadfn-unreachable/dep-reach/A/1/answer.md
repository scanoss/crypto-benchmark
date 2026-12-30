The application's entry point is `main()` in `app/main.py`. It calls only `liba.checksum`, which calls `libb.codec.checksum`. That function is a plain XOR loop and does no cryptography.

I found two cryptographic uses in the dependencies. Both are in `libb/codec.py` (package `cbench-deadfn-libb`, a transitive dependency through `cbench-deadfn-liba`). I read this file in the installed copy in the venv, and its source copy matches. Neither use is reachable from the entry point:

- **Lines 8–8:** `sign()` computes HMAC-SHA256. `liba.sign` wraps it, but nothing in the application calls `liba.sign`. It is unreachable.
- **Line 19:** `legacy_digest()` computes SHA-1. Nothing calls it at all. It is unreachable.

`liba/__init__.py` makes no cryptographic calls of its own.

```json
{"claims": [
{"component": "cbench-deadfn-libb", "file": "libb/codec.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "cbench-deadfn-libb", "file": "libb/codec.py", "lines": [19, 19], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```