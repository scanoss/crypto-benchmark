The application has one cryptographic use in its dependencies, and its entry point never reaches it.

The use is an HMAC-SHA-256 MAC in `libc/__init__.py`, line 8: `hmac.new(KEY, data, hashlib.sha256).digest()`. It is in the `cbench-depth3-libc` package. That package comes in through `cbench-depth3-liba`, then `cbench-depth3-libb`, then `cbench-depth3-libc`.

Here is the call chain I read in the source:
- `liba.seal` calls `libb.seal`, which calls `libc.mac`, which runs the HMAC.
- `app/main.py` defines `run(data)`, which calls `liba.seal`.
- The entry point is `main()`, under `if __name__ == "__main__"`. It only prints "hello" and never calls `run`. `run.txt` shows the same output.

So no call path from the entry point reaches the HMAC. That matches the scanner's "unreachable" result. If something else called `run()`, the verdict would change to reachable.

```json
{"claims": [{"component": "pkg:pypi/cbench-depth3-libc@1.0.0", "file": "libc/__init__.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```