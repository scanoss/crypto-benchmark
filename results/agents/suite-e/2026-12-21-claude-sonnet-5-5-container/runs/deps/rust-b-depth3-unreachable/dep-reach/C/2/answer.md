The dependencies contain one cryptographic use, and the application never reaches it from its entry point.

The use is an HMAC-SHA256 computation in `cbench-depth3-libc` (`src/lib.rs`, line 7). The call is `Hmac::<Sha256>::new_from_slice(KEY)`, inside `mac()`. The scanner listed it twice, as two findings on the same line, and I report it once.

The chain of calls leading to it is `cbench_depth3_liba::seal`, then `cbench_depth3_libb::seal`, then `cbench_depth3_libc::mac`. The application's only caller of that chain is `run()`. `main()` prints "hello" and never calls `run()`, and `run()` is marked `#[allow(dead_code)]`. No path from `main` reaches the HMAC call, so it is unreachable. I read the source of the application and the three dependency crates to confirm this.

```json
{"claims": [{"component": "pkg:cargo/cbench-depth3-libc@1.0.0", "file": "src/lib.rs", "lines": [7, 7], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "unreachable"}]}
```