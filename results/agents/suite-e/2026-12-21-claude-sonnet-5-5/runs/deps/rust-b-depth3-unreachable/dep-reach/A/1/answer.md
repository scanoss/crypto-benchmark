The application never reaches any dependency cryptography. `main` only prints "hello". The function `run`, which calls `cbench_depth3_liba::seal`, is dead code that nothing calls. The call chain is `run` → `liba::seal` → `libb::seal` → `libc::mac`.

The one cryptographic use in a dependency is in `cbench-depth3-libc`. `mac` (lines 6–10) computes HMAC-SHA256 over the data with a hard-coded key. No call path from `main` reaches it, so it is unreachable.

The `hmac` and `sha2` crates sit below `libc`, but their sources aren't in the project directory. I read only the project's own crates and did not report anything inside them.

```json
{"claims": [{"component": "cbench-depth3-libc", "file": "src/lib.rs", "lines": [7, 9], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```