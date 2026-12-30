Neither cryptographic use in the dependencies is reachable from the entry point.

The entry point, `app/main.py`, calls only `liba.checksum`. That calls `libb.codec.checksum`, which is a plain XOR loop and does no cryptography.

The two uses are both in `libb/libb/codec.py` (package `cbench-deadfn-libb`, a transitive dependency):
- **Line 8, `hmac.new(KEY, data, hashlib.sha256)` in `sign`:** unreachable. `liba.sign` calls it, but nothing in `main` calls `liba.sign`.
- **Line 19, `hashlib.sha1(data)` in `legacy_digest`:** unreachable. Nothing calls this function.

I read the source trees in the project directory and didn't inspect the installed copies under `venv`. I assumed they match.

```json
{"claims": [{"component": "cbench-deadfn-libb", "file": "libb/codec.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}, {"component": "cbench-deadfn-libb", "file": "libb/codec.py", "lines": [19, 19], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}]}
```