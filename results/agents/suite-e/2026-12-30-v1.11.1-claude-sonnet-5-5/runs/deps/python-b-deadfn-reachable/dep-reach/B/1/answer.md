The inventory lists two cryptographic uses in the application's dependencies. Both are in `cbench-deadfn-libb`, which the application pulls in through `cbench-deadfn-liba`. One is reachable from the entry point and one is not.

- **Reachable:** `libb/codec.py` line 8 computes an HMAC-SHA-256 tag with `hmac.new`. The scanner's call chain is `liba.sign`, then `libb.codec.sign`, then `hmac.HMAC.digest`.
- **Unreachable:** `libb/codec.py` line 19 computes a SHA-1 digest with `hashlib.sha1`. No call path from the entry point reaches it. I didn't open the source myself. This rests on the scanner's reachability result.

Neither use is a post-quantum concern. The scanner marks both as not applicable. SHA-1 is a weak hash, but the application never calls it.

```json
{"claims": [
{"component": "pkg:pypi/cbench-deadfn-libb@1.0.0", "file": "libb/codec.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "pkg:pypi/cbench-deadfn-libb@1.0.0", "file": "libb/codec.py", "lines": [19, 19], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```