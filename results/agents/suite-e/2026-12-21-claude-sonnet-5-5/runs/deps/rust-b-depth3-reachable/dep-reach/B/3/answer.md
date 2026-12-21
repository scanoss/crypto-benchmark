The inventory shows one cryptographic use in the dependencies, and the application reaches it. The inventory has two findings, but both point to the same call, so I report it once.

The call is in `cbench-depth3-libc` at `src/lib.rs`, line 7. It computes an HMAC-SHA256 tag with `Hmac::<Sha256>::new_from_slice(KEY)`. The call chain from the entry point is `cbench-depth3-app.run`, then `cbench_depth3_liba.seal`, then `cbench_depth3_libb.seal`, then `cbench_depth3_libc.mac`.

The inventory lists no unreachable cryptography. HMAC-SHA256 is a symmetric primitive, so it is not a post-quantum migration concern.

```json
{"claims": [{"component": "pkg:cargo/cbench-depth3-libc@1.0.0", "file": "src/lib.rs", "lines": [7, 7], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```