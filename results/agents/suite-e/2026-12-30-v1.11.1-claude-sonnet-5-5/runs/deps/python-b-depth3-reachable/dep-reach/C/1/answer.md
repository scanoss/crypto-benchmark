The inventory has one cryptographic use in the dependencies, and the scanner marks it reachable. I took the reachability from the scanner's call chain and did not check the entry point or the source files myself.

The use is an HMAC-SHA-256 tag in `libc/__init__.py` at line 8, in `cbench-depth3-libc` 1.0.0. The call is `hmac.new(KEY, data, hashlib.sha256).digest()`. The scanner's call chain reaches it through `liba.seal`, then `libb.seal`, then `libc.mac`. The dependency path is `liba`, then `libb`, then `libc`.

The scanner found no other cryptographic calls in any dependency, so nothing is unreachable. HMAC-SHA-256 is not affected by the post-quantum migration.

```json
{"claims": [{"component": "pkg:pypi/cbench-depth3-libc@1.0.0", "file": "libc/__init__.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```