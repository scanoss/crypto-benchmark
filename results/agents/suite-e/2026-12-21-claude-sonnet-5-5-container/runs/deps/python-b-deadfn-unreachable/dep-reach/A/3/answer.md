Only one cryptographic call in the dependencies is reachable from the entry point. The other two are not.

The entry point is `app/main.py`. It calls `liba.checksum`, which calls `libb.codec.checksum`. That function is a plain XOR loop and does no cryptography.

The two dependencies are `cbench-deadfn-liba` and `cbench-deadfn-libb`. The cryptographic calls are all in `libb/codec.py`:
- **Unreachable:** `codec.sign` (line 8) computes an HMAC-SHA-256. Only `liba.sign` calls it, and nothing in the application calls `liba.sign`.
- **Unreachable:** `codec.legacy_digest` (line 19) computes SHA-1. Nothing calls it.
- **Hash inside the HMAC:** the `hashlib.sha256` at line 8 is passed to `hmac.new` as the digest constructor, not called separately. I counted it once, as the HMAC.

I read the project's `liba` and `libb` source directories, not the copies in the venv's `site-packages`. I didn't diff the two.

Because no cryptography is reachable, no reachable claim appears below.

```json
{"claims": [
{"component": "cbench-deadfn-libb", "file": "libb/codec.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "cbench-deadfn-libb", "file": "libb/codec.py", "lines": [19, 19], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```