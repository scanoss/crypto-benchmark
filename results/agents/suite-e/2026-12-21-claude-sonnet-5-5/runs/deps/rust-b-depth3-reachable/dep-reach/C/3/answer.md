The application reaches one cryptographic use in its dependencies, and it never calls any other. The inventory lists two findings, but both point at the same call, so I report it once.

The use is an HMAC-SHA256 tag computed in `cbench-depth3-libc` (`src/lib.rs`, line 7). Lines 8–9 of that function feed it data and finalize the tag. The call path from the entry point is:

`cbench-depth3-app.run` → `cbench_depth3_liba.seal` → `cbench_depth3_libb.seal` → `cbench_depth3_libc.mac` → `Hmac::<Sha256>::new_from_slice`

A search of the project's Rust sources for HMAC, SHA, `update` and `finalize` found only this function. The inventory shows nothing unreachable.

```json
{"claims": [{"component": "pkg:cargo/cbench-depth3-libc@1.0.0", "file": "src/lib.rs", "lines": [7, 9], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```