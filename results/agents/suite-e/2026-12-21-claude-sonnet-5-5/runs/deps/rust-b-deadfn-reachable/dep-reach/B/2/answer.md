The inventory shows two findings that point at the same HMAC-SHA256 call and one SHA-1 call. All three are in `src/codec.rs` of `cbench-deadfn-libb@1.0.0`, which the application reaches through `cbench-deadfn-liba@1.0.0`.

- **Reachable:** the HMAC-SHA256 tag at line 7 of `src/codec.rs`. The call chain runs from `main` through `cbench_deadfn_liba.sign` and `cbench_deadfn_libb::codec.sign` to `Hmac::<Sha256>::new_from_slice`. Findings 1 and 2 are the same call, so I report it once.
- **Unreachable:** the SHA-1 digest at line 18 of `src/codec.rs`. No call path from the entry point reaches it. Its chain contains only `digest.Output.to_vec`.

None of the three uses is a post-quantum concern. The scanner marks them all as not applicable.

```json
{"claims": [
{"component": "pkg:cargo/cbench-deadfn-libb@1.0.0", "file": "src/codec.rs", "lines": [7, 7], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "reachable"},
{"component": "pkg:cargo/cbench-deadfn-libb@1.0.0", "file": "src/codec.rs", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```