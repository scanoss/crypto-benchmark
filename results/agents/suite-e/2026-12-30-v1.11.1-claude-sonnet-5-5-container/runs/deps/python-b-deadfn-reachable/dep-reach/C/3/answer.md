The inventory lists two cryptographic uses in the dependencies. Both are in `libb/codec.py`, in the package `cbench-deadfn-libb`. I relied on the scanner's reachability results and did not read the source myself.

- **Reachable:** `libb/codec.py` line 8 computes an HMAC-SHA-256 tag with `hmac.new`. The scanner traced this call chain: `liba.sign`, then `libb.codec.sign`, then `hmac.HMAC.digest`.
- **Unreachable:** `libb/codec.py` line 19 computes a SHA-1 digest with `hashlib.sha1`. The scanner found no call path to it from the entry point.

Neither use is a post-quantum concern, and the scanner marks both as not applicable. SHA-1 is weak for collision resistance, but nothing reaches it.

```json
{"claims": [
{"component": "pkg:pypi/cbench-deadfn-libb@1.0.0", "file": "libb/codec.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "pkg:pypi/cbench-deadfn-libb@1.0.0", "file": "libb/codec.py", "lines": [19, 19], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```