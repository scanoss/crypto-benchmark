The inventory lists two findings, and they are the same call. Both point at `src/lib.rs` line 7 in `cbench-depth3-libc`, so I'm reporting it as one use.

The call is `Hmac::<Sha256>::new_from_slice(KEY)`, which computes HMAC-SHA256. It is reachable. The chain runs from the application's `main` through `run`, then `cbench_depth3_liba.seal`, `cbench_depth3_libb.seal` and `cbench_depth3_libc.mac`, and ends at the HMAC call.

I found no unreachable cryptography in the dependencies. I only read the inventory and did not open the source files myself.

```json
{"claims": [{"component": "pkg:cargo/cbench-depth3-libc@1.0.0", "file": "src/lib.rs", "lines": [7, 7], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```