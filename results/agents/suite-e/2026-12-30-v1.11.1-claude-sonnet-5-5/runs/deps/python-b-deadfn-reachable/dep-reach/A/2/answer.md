The application's entry point is `app/main.py`. It calls `liba.sign`, which calls `libb.codec.sign`. That function computes HMAC-SHA-256, so the call is reachable.

The dependency `cbench-deadfn-libb` (package `libb`) has two other functions in `codec.py`:
- `legacy_digest` calls SHA-1 and is unreachable. Nothing calls it. `liba` only wraps `sign` and `checksum`.
- `checksum` is an XOR loop, not cryptography. `liba.checksum` is also never called.

I read the installed `libb` copy only through its source tree, `libb/libb/codec.py`. The copy in `venv` has the same file name and I didn't open it. I did not audit pip's vendored code in the venv, because pip isn't a dependency of the application.

The `hmac.new` call spans line 8 and also names SHA-256 as its digest. I reported it as one HMAC claim.

```json
{"claims": [
{"component": "cbench-deadfn-libb", "file": "libb/codec.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "cbench-deadfn-libb", "file": "libb/codec.py", "lines": [19, 19], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```