The inventory has one cryptographic use inside the application's dependencies, and the application reaches it from its entry point. It is an HMAC-SHA-256 tag computed in `libc/__init__.py` at line 8 with `hmac.new(KEY, data, hashlib.sha256).digest()`. The package is `cbench-depth3-libc` 1.0.0, a transitive dependency.

The scanner traces the path as `liba.seal`, then `libb.seal`, then `libc.mac`, then `hmac.HMAC.digest`. The dependency chain is `liba`, then `libb`, then `libc`. I did not open the source files. The reachable verdict comes from the scanner's own call-chain data.

HMAC-SHA-256 is a symmetric MAC and is not a post-quantum migration concern. The scanner reports it as not applicable.

There are no unreachable uses in the inventory.

```json
{"claims": [{"component": "pkg:pypi/cbench-depth3-libc@1.0.0", "file": "libc/__init__.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```