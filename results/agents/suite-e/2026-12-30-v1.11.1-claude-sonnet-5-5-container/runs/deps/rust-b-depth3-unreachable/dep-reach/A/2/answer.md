No external crate sources are installed, so the only cryptography I can see is in the path dependency `cbench-depth3-libc`. It is not reachable from the entry point.

The dependency chain is app → liba → libb → libc, and libc depends on `hmac` and `sha2`.

- **Entry point:** `main` in `app/src/main.rs` only prints "hello". `run` is the only function that calls `cbench_depth3_liba::seal`, and nothing calls `run`. It is marked `#[allow(dead_code)]`.
- **The chain below it:** `liba::seal` calls `libb::seal`, which calls `libc::mac`. That chain is intact, but no path from `main` reaches it.
- **The cryptographic use:** `libc::mac` (`libc/src/lib.rs`, lines 26–28) builds an HMAC-SHA-256 with `Hmac::<Sha256>::new_from_slice`, then calls `update` and `finalize`. It is unreachable.

I didn't report calls inside the `hmac` and `sha2` crates themselves, because their sources aren't on disk to inspect.

```json
{"claims": [{"component": "cbench-depth3-libc", "file": "src/lib.rs", "lines": [26, 28], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```