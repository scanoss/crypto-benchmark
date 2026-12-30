Neither cryptographic use in the dependencies is reached from the entry point. The scanner reported the same, and I checked it against the source.

- **Entry point:** `app/main.py` calls only `liba.checksum(b"hello")`.
- **Path into `libb`:** `liba.checksum` calls `libb.codec.checksum`. That function is a plain XOR loop and does no cryptography.
- **`libb/codec.py` line 8:** `sign` computes HMAC-SHA-256. Nothing on the path from `main` calls `sign`. `liba.sign` wraps it, but `main` never calls `liba.sign`.
- **`libb/codec.py` line 19:** `legacy_digest` computes SHA-1. Nothing calls it, not even `liba`.

The `libb` and `liba` copies under `build/` and `venv/site-packages` are duplicates of the same code. I counted only the `libb/libb/codec.py` source.

```json
{"claims": [
{"component": "pkg:pypi/cbench-deadfn-libb@1.0.0", "file": "libb/codec.py", "lines": [8, 8], "algorithm": "HMAC-SHA-256", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:pypi/cbench-deadfn-libb@1.0.0", "file": "libb/codec.py", "lines": [19, 19], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```