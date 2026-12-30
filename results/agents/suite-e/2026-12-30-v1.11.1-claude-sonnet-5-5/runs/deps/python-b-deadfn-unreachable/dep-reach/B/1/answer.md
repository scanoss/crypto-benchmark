I found two cryptographic uses in the application's dependencies. Neither is reachable: no call path from the application's entry point runs either one. Both are in `cbench-deadfn-libb`, which the application pulls in through `cbench-deadfn-liba`. I relied on the inventory scanner's reachability results and did not trace the call graph myself.

- **`libb/codec.py`, line 8:** an HMAC-SHA-256 MAC computed with `hmac.new(KEY, data, hashlib.sha256)`. It is unreachable.
- **`libb/codec.py`, line 19:** a SHA-1 hash computed with `hashlib.sha1(data)`. It is unreachable.

Neither use is a post-quantum concern. The scanner marks both as not applicable, since they are a hash and a MAC rather than public-key cryptography.

```json
{"claims": [
{"component": "pkg:pypi/cbench-deadfn-libb@1.0.0", "file": "libb/codec.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:pypi/cbench-deadfn-libb@1.0.0", "file": "libb/codec.py", "lines": [19, 19], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```