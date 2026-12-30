The application's entry point is `app/main.py`. Its `main()` calls `liba.sign`, which calls `libb.codec.sign`. That function computes an HMAC-SHA256, so it is reachable. `legacy_digest` in `libb/codec.py` computes SHA-1, but nothing calls it, so it is unreachable. `checksum` is a plain XOR loop and is not cryptography.

I read the installed copies of both packages in the venv's `site-packages` and traced the calls through them. I did not run the application.

- **Reachable:** `libb/codec.py` line 8, `hmac.new(KEY, data, hashlib.sha256)`. This is HMAC with SHA-256 used as a MAC.
- **Unreachable:** `libb/codec.py` line 19, `hashlib.sha1(data)`. This is a SHA-1 hash.

```json
{"claims": [
{"component": "cbench-deadfn-libb", "file": "libb/codec.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "cbench-deadfn-libb", "file": "libb/codec.py", "lines": [19, 19], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```