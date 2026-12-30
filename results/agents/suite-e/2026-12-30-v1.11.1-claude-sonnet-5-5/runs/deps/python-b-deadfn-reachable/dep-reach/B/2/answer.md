The inventory lists two cryptographic uses in the dependencies. Both are in `libb/codec.py`, in the package `cbench-deadfn-libb`. That package is pulled in through `cbench-deadfn-liba`.

- **Reachable:** HMAC-SHA-256 at line 8 (`hmac.new(KEY, data, hashlib.sha256).digest()`). The scanner's call chain is `liba.sign`, then `libb.codec.sign`, then `hmac.HMAC.digest`.
- **Unreachable:** SHA-1 at line 19 (`hashlib.sha1(data).digest()`). The scanner found no call path to it from the entry point.

I took both verdicts from the scanner's reachability field and did not trace the call paths myself.

```json
{"claims": [
{"component": "pkg:pypi/cbench-deadfn-libb@1.0.0", "file": "libb/codec.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "pkg:pypi/cbench-deadfn-libb@1.0.0", "file": "libb/codec.py", "lines": [19, 19], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```