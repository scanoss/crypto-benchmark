The inventory shows two cryptographic uses in dependencies, both in `libb/codec.py` in `cbench-deadfn-libb`. I didn't open the source files. The verdicts below are the scanner's reachability results.

- **Reachable:** `libb/codec.py` line 8 computes an HMAC-SHA-256 tag with `hmac.new(KEY, data, hashlib.sha256).digest()`. The scanner's call chain is `liba.sign` → `libb.codec.sign` → `hmac.HMAC.digest`.
- **Unreachable:** `libb/codec.py` line 19 computes a SHA-1 digest with `hashlib.sha1(data).digest()`. The scanner found no call path to it from the entry point.

Neither algorithm is a post-quantum concern. The scanner marks both as not applicable. SHA-1 is weak for other reasons, but the application never calls it.

```json
{"claims": [
{"component": "pkg:pypi/cbench-deadfn-libb@1.0.0", "file": "libb/codec.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "pkg:pypi/cbench-deadfn-libb@1.0.0", "file": "libb/codec.py", "lines": [19, 19], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```