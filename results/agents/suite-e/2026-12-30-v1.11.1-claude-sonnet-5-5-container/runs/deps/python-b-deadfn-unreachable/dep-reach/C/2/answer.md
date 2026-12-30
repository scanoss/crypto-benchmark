The application's entry point is `app/main.py`. Its `main()` calls `liba.checksum`, which calls `codec.checksum` in `libb`. That function is a plain XOR loop and uses no cryptography.

The inventory found two cryptographic uses in the dependencies, both in `libb/codec.py` (package `cbench-deadfn-libb` 1.0.0). I read the source and confirmed that neither is reached from the entry point:

- **Lines 7–8, `sign`:** It computes HMAC-SHA-256. `liba.sign` wraps it, but nothing in `app/main.py` calls either function, so it is unreachable.
- **Lines 18–19, `legacy_digest`:** It computes a SHA-1 digest. Nothing calls it, so it is unreachable.

No dependency cryptography is reachable from the entry point.

```json
{"claims": [
{"component": "pkg:pypi/cbench-deadfn-libb@1.0.0", "file": "libb/codec.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:pypi/cbench-deadfn-libb@1.0.0", "file": "libb/codec.py", "lines": [19, 19], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```