The application's entry point is `app/main.py`. Its `main()` calls only `liba.checksum`, and that calls `libb.codec.checksum`. That function is a plain XOR loop with no cryptography in it.

The dependencies are `cbench-deadfn-liba`, which requires `cbench-deadfn-libb`. I read the installed copies in the venv. `libb/codec.py` has two cryptographic uses:

- **`libb/codec.py` line 8, HMAC-SHA-256 in `sign()`: unreachable.** `liba.sign` calls `codec.sign`, but nothing in the application calls `liba.sign`.
- **`libb/codec.py` line 19, SHA-1 in `legacy_digest()`: unreachable.** Nothing in the application or in `liba` calls it.

The application reaches no cryptography in its dependencies. `liba/__init__.py` has no cryptographic calls of its own.

I split each use into one claim, so the HMAC-SHA-256 call gets a `mac` claim and a `hash` claim.

```json
{"claims": [
{"component": "cbench-deadfn-libb", "file": "libb/codec.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "cbench-deadfn-libb", "file": "libb/codec.py", "lines": [8, 8], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"},
{"component": "cbench-deadfn-libb", "file": "libb/codec.py", "lines": [19, 19], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```