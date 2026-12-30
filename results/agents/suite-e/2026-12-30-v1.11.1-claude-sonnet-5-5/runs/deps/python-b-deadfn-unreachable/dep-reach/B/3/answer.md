The inventory lists two cryptographic uses in the dependencies, and the application's entry point reaches neither. I didn't open the individual findings for their full call chains, so the verdicts rest on the scanner's reachability flag.

Both are in `cbench-deadfn-libb` 1.0.0. The application gets it through `cbench-deadfn-liba`.

- **`libb/codec.py`, line 8:** `hmac.new(KEY, data, hashlib.sha256).digest()` computes an HMAC-SHA-256. The verdict is unreachable.
- **`libb/codec.py`, line 19:** `hashlib.sha1(data).digest()` computes a SHA-1 hash. The verdict is unreachable.

Neither use is a public-key algorithm, so neither is a post-quantum migration concern. Nothing in the dependencies that the application actually runs uses cryptography.

```json
{"claims": [
{"component": "pkg:pypi/cbench-deadfn-libb@1.0.0", "file": "libb/codec.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:pypi/cbench-deadfn-libb@1.0.0", "file": "libb/codec.py", "lines": [19, 19], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```