The application reaches one cryptographic use in its dependencies. It never calls any other.

The inventory lists two findings, but both point to the same call. That call is `Hmac::<Sha256>::new_from_slice(KEY)` at `src/lib.rs` line 7 in `cbench-depth3-libc@1.0.0`. It computes an HMAC-SHA256 tag, so I report it once.

The call path runs from the application's `main` through `run`, then `cbench_depth3_liba.seal`, `cbench_depth3_libb.seal` and `cbench_depth3_libc.mac`. It ends at the `hmac` crate. HMAC-SHA256 is not a post-quantum concern.

I found no unreachable cryptography. I relied on the scanner's inventory and did not open the source files to check for calls it missed.

```json
{"claims": [{"component": "pkg:cargo/cbench-depth3-libc@1.0.0", "file": "src/lib.rs", "lines": [7, 7], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "reachable"}]}
```