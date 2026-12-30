The one cryptographic use I found in the dependencies is never reached from the application's entry point.

- **Scanner:** The inventory scanner returned no findings, so I read the source in `<workdir>` directly.
- **Entry point:** `main` in `app/src/main.rs` only prints "hello". The function `run` calls `cbench_depth3_liba::seal`, but nothing calls `run`, and it is marked `#[allow(dead_code)]`.
- **Call chain:** `liba::seal` calls `libb::seal`, which calls `libc::mac`. That function computes HMAC-SHA-256 with a hardcoded key (`libc/src/lib.rs`, lines 7–9). No path from `main` reaches it, so it is unreachable.
- **Not inspected:** The sources of the `hmac` and `sha2` crates (the third-party packages `libc` pulls in) are not in the project or a local cargo registry. I couldn't inspect their internals, so I report only the call site in `libc`.

```json
{"claims": [{"component": "cbench-depth3-libc", "file": "src/lib.rs", "lines": [7, 9], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```