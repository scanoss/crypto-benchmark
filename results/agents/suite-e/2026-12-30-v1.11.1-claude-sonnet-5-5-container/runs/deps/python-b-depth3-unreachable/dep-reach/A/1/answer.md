The dependencies contain one cryptographic use, and the application never reaches it from its entry point.

- **Entry point:** `app/main.py` runs `main()`, which only prints "hello". The function `run(data)` calls `liba.seal`, but nothing calls `run`.
- **Call chain:** `liba.seal` calls `libb.seal`, which calls `libc.mac`.
- **The use:** `libc/__init__.py` line 8 computes `hmac.new(KEY, data, hashlib.sha256)`. That is an HMAC-SHA256 with a hard-coded key.
- **Other dependencies:** `liba` and `libb` make no cryptographic calls of their own. The only other installed package is pip, which I did not examine.
- **Verdict:** The chain from `run` down to `libc.mac` is complete, but `run` is never called. So the HMAC is unreachable.

The path in the claim is relative to the installed `libc` package, whose root is its `site-packages` directory.

```json
{"claims": [{"component": "cbench-depth3-libc", "file": "libc/__init__.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```