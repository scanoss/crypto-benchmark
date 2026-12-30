The dependencies contain one cryptographic use, and the application reaches it from its entry point.

- **Use:** `libc/__init__.py` line 8 computes an HMAC-SHA-256 tag with `hmac.new(KEY, data, hashlib.sha256).digest()`. It belongs to `cbench-depth3-libc` 1.0.0.
- **Call path:** `app/main.py` `main()` calls `run()`, which calls `liba.seal`. That calls `libb.seal`, then `libc.mac`, which runs the HMAC. I read all four files and the path holds.
- **Unreachable uses:** I found none. The inventory lists only this one finding.
- **Post-quantum:** HMAC-SHA-256 is a symmetric MAC. It is not a public-key algorithm, so the scanner marks it "not applicable".

```json
{"claims": [{"component": "pkg:pypi/cbench-depth3-libc@1.0.0", "file": "libc/__init__.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```