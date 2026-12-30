The application reaches one cryptographic use in its dependencies, and it never calls any other. The scanner reports no unreachable cryptography.

The use is an HMAC-SHA256 tag computed in `cbench-depth3-libc`, at `src/lib.rs` line 7. It is built with `Hmac::<Sha256>::new_from_slice(KEY)`. I read the source file and confirmed the call. The `update` and `finalize` calls on lines 8–9 finish the same operation, so I count them as part of that one use.

The scanner's call chain shows how the application reaches it from `main`: `cbench-depth3-app.run`, then `cbench_depth3_liba.seal`, then `cbench_depth3_libb.seal`, then `cbench_depth3_libc.mac`. I did not trace this path through the intermediate crates' source myself.

The scanner listed this one call twice, under the names HMAC-SHA256 and HMAC-Sha256. I report it once.

```json
{"claims": [{"component": "pkg:cargo/cbench-depth3-libc@1.0.0", "file": "src/lib.rs", "lines": [7, 7], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "reachable"}]}
```