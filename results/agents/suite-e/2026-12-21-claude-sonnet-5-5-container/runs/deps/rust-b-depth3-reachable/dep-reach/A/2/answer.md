The only cryptography I could see in the dependencies is in `libc`, and the application reaches it from its entry point. The sources for `hmac` and `sha2`, which `libc` depends on, are not installed here: there is no cargo registry or vendor directory. So I could not inspect any cryptographic calls inside those two crates.

The call path is:
- `main` calls `run`.
- `run` calls `cbench_depth3_liba::seal`.
- That calls `cbench_depth3_libb::seal`, which calls `cbench_depth3_libc::mac`.

In `libc/src/lib.rs`, `mac` makes two uses:
- **Line 26:** `Hmac::<Sha256>::new_from_slice(KEY)` creates an HMAC-SHA256 object keyed with a constant.
- **Lines 27–28:** `update` and `finalize` compute the MAC. This is the same HMAC-SHA256 operation, so I report lines 26–28 as one claim rather than two.

`liba` and `libb` contain no cryptographic calls, and no dependency code is unreachable.

```json
{"claims": [{"component": "cbench-depth3-libc", "file": "src/lib.rs", "lines": [26, 28], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```