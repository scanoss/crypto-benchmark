The application's entry point never reaches any cryptography in its dependencies.

- The inventory scanner returned no findings, so I read the source directly.
- `main()` in `app/src/main.rs` only prints "hello". The function `run()` calls `cbench_depth3_liba::seal`, but nothing calls `run()`, and it is marked `#[allow(dead_code)]`.
- The dependency chain is `app → liba::seal → libb::seal → libc::mac`. `libc::mac` computes HMAC-SHA256 with a hard-coded key at `libc/src/lib.rs` lines 7–9. That is the only cryptographic use I found in the dependencies.
- No call path from `main` runs that HMAC, so it is unreachable.
- `hmac` 0.12.1 and `sha2` 0.10.8 are declared dependencies of `libc`, but their sources aren't in the project and I'm offline. I can't list the calls inside them, so I report none for them.

```json
{"claims": [{"component": "cbench-depth3-libc", "file": "src/lib.rs", "lines": [7, 9], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```