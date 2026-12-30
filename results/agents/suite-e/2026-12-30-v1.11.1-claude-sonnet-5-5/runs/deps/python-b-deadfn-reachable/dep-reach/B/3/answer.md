The inventory lists two cryptographic uses in the application's dependencies. The application's entry point reaches one of them and never calls the other.

- **Reachable:** `libb/codec.py` line 8, in `cbench-deadfn-libb`, computes an HMAC-SHA-256 tag with `hmac.new`. The call chain is `liba.sign`, then `libb.codec.sign`, then `hmac.HMAC.digest`. `cbench-deadfn-libb` is a transitive dependency, pulled in through `cbench-deadfn-liba`.
- **Unreachable:** `libb/codec.py` line 19, in the same package, computes a SHA-1 digest with `hashlib.sha1`. No call path from the entry point runs it.

I took both reachability verdicts from the inventory's own reachability results. I didn't open the source files to check them.

```json
{"claims": [
{"component": "pkg:pypi/cbench-deadfn-libb@1.0.0", "file": "libb/codec.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "pkg:pypi/cbench-deadfn-libb@1.0.0", "file": "libb/codec.py", "lines": [19, 19], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```