The entry point is `main()`, which only prints "hello". `run()` is never called, so the chain `run` → `liba.seal` → `libb.seal` → `libc.mac` is not reachable from the entry point.

The only cryptographic use in the dependencies is in `libc/libc/__init__.py`, line 9 of `mac()`: `hmac.new(KEY, data, hashlib.sha256)`. It is an HMAC-SHA256 call, and I mark it unreachable. The `liba`, `libb` and `libc` copies installed in the venv are identical to the source copies. The path is relative to the dependency root.

```json
{"claims": [{"component": "cbench-depth3-libc", "file": "libc/__init__.py", "lines": [9, 9], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```