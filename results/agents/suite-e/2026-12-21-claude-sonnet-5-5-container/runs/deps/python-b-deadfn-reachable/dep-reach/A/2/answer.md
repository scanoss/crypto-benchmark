Two cryptographic uses sit in the dependency `libb`, in `libb/codec.py`. The application's entry point, `main()`, calls `liba.sign`, which calls `codec.sign`. That runs the HMAC-SHA256 call, so it is reachable. `legacy_digest` (SHA-1) is never called from `main()`, so it is unreachable.

I read the source files but did not run the application. The line numbers are counted from 1 in `codec.py`.

- **HMAC-SHA256 (reachable):** `hmac.new(KEY, data, hashlib.sha256)` at line 8 of `libb/codec.py`.
- **SHA-1 (unreachable):** `hashlib.sha1(data)` at line 19 of `libb/codec.py`. It is inside `legacy_digest`.

`checksum` in both libraries is a plain XOR loop, not cryptography. `liba` itself makes no cryptographic calls.

```json
{"claims": [
{"component": "cbench-deadfn-libb", "file": "libb/codec.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "cbench-deadfn-libb", "file": "libb/codec.py", "lines": [19, 19], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```