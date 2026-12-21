The application's entry point never reaches any cryptography in its dependencies.

- **Entry point:** `main` in `app/src/main.rs` only prints "hello". The function `run`, which calls `cbench_depth3_liba::seal`, is dead code and is never called from `main`.
- **Dependency chain:** `liba::seal` calls `libb::seal`, which calls `libc::mac`. `libc::mac` is the only function that does cryptography, an HMAC-SHA256 computation at lines 26–28 of `libc/src/lib.rs`. No path from `main` reaches it, so I marked it unreachable.
- **Not inspected:** The `hmac` and `sha2` crates are not downloaded here (no vendored sources or cargo registry copy). I could not inspect their internals, so I report only the call in `libc`.

I report the HMAC as one use, covering the lines from creating the MAC through finalizing it, which fits in one claim.

```json
{"claims": [{"component": "cbench-depth3-libc", "file": "src/lib.rs", "lines": [26, 28], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```