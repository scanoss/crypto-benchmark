I used the inventory scanner's results and did not open the source files myself. It found two cryptographic uses in the dependencies. Both are in `libb/codec.py` in `cbench-deadfn-libb` 1.0.0, which the application gets through `cbench-deadfn-liba`.

- **Reachable:** line 8 computes an HMAC-SHA-256 tag with `hmac.new`. The scanner traced this call path: `liba.sign` → `libb.codec.sign` → `hmac.HMAC.digest`.
- **Unreachable:** line 19 computes a SHA-1 digest with `hashlib.sha1`. The scanner found no call path to it from the entry point.

```json
{"claims": [
{"component": "pkg:pypi/cbench-deadfn-libb@1.0.0", "file": "libb/codec.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "pkg:pypi/cbench-deadfn-libb@1.0.0", "file": "libb/codec.py", "lines": [19, 19], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```