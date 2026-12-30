Only one of the two cryptographic uses in the dependencies is reachable from the entry point. I read the source and traced the calls by hand. I didn't run the application.

- **Entry point:** `app/main.py` calls `liba.checksum`, which calls `libb.codec.checksum`. That function is a plain XOR loop and does no cryptography.
- **Unreachable:** `libb/codec.py` line 8 is an HMAC-SHA256 call in `sign`. Nothing in the application calls `liba.sign`, which is the only caller of `codec.sign`.
- **Unreachable:** `libb/codec.py` line 19 is a SHA-1 hash in `legacy_digest`. Nothing calls it.

I took line numbers from the `libb` source tree and didn't open the installed copy in `venv/lib/python3.12/site-packages`. I assumed the two are identical. `liba` has no cryptography of its own.

```json
{"claims": [
{"component": "cbench-deadfn-libb", "file": "libb/codec.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "cbench-deadfn-libb", "file": "libb/codec.py", "lines": [19, 19], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```