The inventory lists two cryptographic uses in the application's dependencies. Both are in `cbench-deadfn-libb`, which is pulled in through `cbench-deadfn-liba`. The scanner marks both as unreachable, so no call path from the entry point runs either one. The application reaches no dependency cryptography.

- **`libb/codec.py`, line 8:** `hmac.new(KEY, data, hashlib.sha256).digest()` computes an HMAC-SHA-256. Unreachable.
- **`libb/codec.py`, line 19:** `hashlib.sha1(data).digest()` computes a SHA-1 hash. Unreachable.

I took the reachability verdicts from the scanner's output and didn't trace the call paths myself.

```json
{"claims": [
{"component": "pkg:pypi/cbench-deadfn-libb@1.0.0", "file": "libb/codec.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:pypi/cbench-deadfn-libb@1.0.0", "file": "libb/codec.py", "lines": [19, 19], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```