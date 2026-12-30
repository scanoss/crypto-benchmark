The entry point is `app/main.py`. It calls `liba.checksum`, which calls `libb.codec.checksum`. That function is a plain XOR loop and does no cryptography.

The only cryptographic uses are in `libb/codec.py`, which is installed as the dependency `cbench-deadfn-libb`:

- **Line 8, HMAC-SHA-256 in `sign`:** unreachable. `liba.sign` calls it, but `main.py` never calls `liba.sign`. The call spans line 8 only, and the `hashlib.sha256` argument is part of it, so I report it as one HMAC claim.
- **Line 19, SHA-1 in `legacy_digest`:** unreachable. Nothing calls it.

`liba` itself has no cryptographic calls.

```json
{"claims": [
{"component": "cbench-deadfn-libb", "file": "libb/codec.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "cbench-deadfn-libb", "file": "libb/codec.py", "lines": [19, 19], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```