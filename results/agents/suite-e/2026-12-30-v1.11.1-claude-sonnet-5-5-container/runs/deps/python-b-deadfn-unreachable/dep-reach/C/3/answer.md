The application's entry point, `app/main.py`, calls `liba.checksum`. That function calls `libb.codec.checksum`, which is a plain XOR loop and uses no cryptography.

The dependencies contain two cryptographic uses, both in `libb/codec.py` (package `cbench-deadfn-libb`, pulled in through `cbench-deadfn-liba`). Neither is reachable:

- **Line 8, HMAC-SHA-256:** this is in `codec.sign`. `liba.sign` wraps it, but nothing in the application calls `liba.sign`.
- **Line 19, SHA-1:** this is in `codec.legacy_digest`. No code calls it.

The inventory scanner also marks both as unreachable, and I confirmed that by reading the source.

```json
{"claims": [
{"component": "pkg:pypi/cbench-deadfn-libb@1.0.0", "file": "libb/codec.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:pypi/cbench-deadfn-libb@1.0.0", "file": "libb/codec.py", "lines": [19, 19], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```