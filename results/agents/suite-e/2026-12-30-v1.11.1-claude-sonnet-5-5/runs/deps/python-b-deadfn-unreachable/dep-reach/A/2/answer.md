The application's entry point is `main.py`. It calls `liba.checksum`, which calls `libb.codec.checksum`. That function is a plain XOR loop and does no cryptography.

Two dependencies are installed, `liba` and `libb`. `liba` has no cryptographic calls of its own. All the cryptographic uses are in `libb/codec.py`, and none of them is reachable from the entry point:

- **Line 8, `sign`:** HMAC-SHA256. `liba.sign` calls it, but nothing in the application calls `liba.sign`, so it is unreachable. Its call spans line 8 and covers the `hmac.new` call, which has SHA-256 as its digest.
- **Line 19, `legacy_digest`:** SHA-1. Nothing calls this function, so it is unreachable.

I read the source with the file tools only, and I did not run anything.

```json
{"claims": [
{"component": "cbench_deadfn_libb", "file": "libb/codec.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "cbench_deadfn_libb", "file": "libb/codec.py", "lines": [19, 19], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```