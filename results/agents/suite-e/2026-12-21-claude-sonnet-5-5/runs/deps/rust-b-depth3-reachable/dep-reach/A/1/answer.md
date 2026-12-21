The application reaches one cryptographic use in its dependencies, and I found no unreachable ones.

The call path is `main` → `run` → `cbench_depth3_liba::seal` (`liba/src/lib.rs`) → `cbench_depth3_libb::seal` (`libb/src/lib.rs`) → `cbench_depth3_libc::mac` (`libc/src/lib.rs`).

In `libc/src/lib.rs`, lines 7–9 build an HMAC-SHA256 with `Hmac::<Sha256>::new_from_slice`, feed it the data, and finalize it. Both `main` and `run` are used, even though they carry `#[allow(dead_code)]`.

The source of the `hmac` and `sha2` crates isn't in the working directory, so I couldn't inspect their internals. I report only the call that `libc` makes into them. I read the source of `liba`, `libb`, `libc` and the app. I did not read `app/Cargo.lock`.

```json
{"claims": [{"component": "cbench-depth3-libc", "file": "src/lib.rs", "lines": [7, 9], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```