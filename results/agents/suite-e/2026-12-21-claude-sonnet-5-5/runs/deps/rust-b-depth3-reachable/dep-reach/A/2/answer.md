The application reaches one cryptographic use in its dependencies, an HMAC-SHA-256 call in `libc`, and I found no unreachable use. I read only the local crate sources, because the `hmac` and `sha2` sources are not in the tree.

The call path is `main` → `run` → `cbench_depth3_liba::seal` → `cbench_depth3_libb::seal` → `cbench_depth3_libc::mac`. `mac` creates the HMAC with a hardcoded key (`Hmac::<Sha256>::new_from_slice`), updates it with the data and finalizes it, at lines 7–9 of `libc/src/lib.rs`.

`run` is marked `#[allow(dead_code)]`, but `main` calls it, so the path is live.

`liba` and `libb` only forward the call. They make no cryptographic calls of their own.

```json
{"claims": [{"component": "cbench-depth3-libc", "file": "src/lib.rs", "lines": [7, 9], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```