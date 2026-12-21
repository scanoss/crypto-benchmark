The inventory has three findings, all in `src/codec.rs` of `cbench-deadfn-libb@1.0.0`. The application reaches it through `cbench-deadfn-liba`.

- **HMAC-SHA256, line 7: reachable.** The call chain runs from `main` through `cbench_deadfn_liba.sign` and `cbench_deadfn_libb::codec.sign` to `Hmac::<Sha256>::new_from_slice`. The scanner reported this call twice, as findings 1 and 2. They are one use, so I report it once.
- **SHA-1, line 18: unreachable.** `sha1::Sha1::digest` has no call path from the entry point.

```json
{"claims": [
{"component": "pkg:cargo/cbench-deadfn-libb@1.0.0", "file": "src/codec.rs", "lines": [7, 7], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "reachable"},
{"component": "pkg:cargo/cbench-deadfn-libb@1.0.0", "file": "src/codec.rs", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```