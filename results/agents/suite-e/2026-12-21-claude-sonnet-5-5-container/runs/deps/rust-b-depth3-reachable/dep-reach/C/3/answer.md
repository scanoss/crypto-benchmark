The inventory shows one cryptographic use in the dependencies, and the application reaches it. The scanner reported it twice, as two findings for the same call. I merged them into one claim. I did not open the source file, so this rests on the inventory alone.

- **What it is:** an HMAC-SHA256 computation, built with `Hmac::<Sha256>::new_from_slice(KEY)`. It is in `src/lib.rs` line 7 of `cbench-depth3-libc@1.0.0`.
- **How it is reached:** the scanner's call chain starts at the application's `main` and runs `run`, then `cbench_depth3_liba.seal`, then `cbench_depth3_libb.seal`, then `cbench_depth3_libc.mac`, which reaches the HMAC call.
- **Unreachable cryptography:** the inventory lists none. Nothing in the dependencies is reported as never called.

```json
{"claims": [{"component": "pkg:cargo/cbench-depth3-libc@1.0.0", "file": "src/lib.rs", "lines": [7, 7], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "reachable"}]}
```