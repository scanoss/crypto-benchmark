The inventory has two findings. Both are the same call, so I report it once. It is an HMAC-SHA256 computation in `cbench-depth3-libc` at `src/lib.rs` line 7: `Hmac::<Sha256>::new_from_slice(KEY)`.

The application reaches it from `main`. The call chain is `cbench-depth3-app.run`, then `cbench_depth3_liba.seal`, then `cbench_depth3_libb.seal`, then `cbench_depth3_libc.mac`. The dependency path is liba → libb → libc.

The inventory lists no unreachable cryptography in the dependencies. I only have the scanner's findings and did not read the source myself.

```json
{"claims": [{"component": "pkg:cargo/cbench-depth3-libc@1.0.0", "file": "src/lib.rs", "lines": [7, 7], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "reachable"}]}
```