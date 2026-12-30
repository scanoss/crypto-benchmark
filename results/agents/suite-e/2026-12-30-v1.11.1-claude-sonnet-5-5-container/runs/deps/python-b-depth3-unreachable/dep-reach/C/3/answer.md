The application has one cryptographic use in its dependencies, and the entry point never reaches it. That use is an HMAC-SHA-256 call in `libc/__init__.py`, line 8: `hmac.new(KEY, data, hashlib.sha256).digest()`. It sits in the transitive dependency `cbench-depth3-libc`. The scanner's inventory lists only this one finding, and its reachability analysis marks it unreachable. I checked that against the source.

The call chain exists, but nothing at the entry point starts it:
- `app/main.py` defines `run(data)`, which calls `liba.seal`. That calls `libb.seal`, then `libc.mac`, and so reaches the HMAC.
- The entry point is `main()` under `if __name__ == "__main__"`. It only prints "hello" and never calls `run()`.
- `run.txt` shows "hello" as the program's output, which fits that.

The app imports `liba`, and `liba` imports `libb` and `libc`, but an import doesn't call anything. A scanner that follows imports might report this HMAC as reachable. A path from the entry point would exist only if some caller invoked `run()`.

The file path for the claim is `libc/__init__.py` in the dependency's own root, as the inventory reports it. The installable package source is at `libc/libc/__init__.py` in the project tree.

```json
{"claims": [{"component": "pkg:pypi/cbench-depth3-libc@1.0.0", "file": "libc/__init__.py", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```